package check

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFindingParsers(t *testing.T) {
	cases := []struct {
		name   string
		parse  func(string) (string, bool)
		line   string
		want   string
		wantOK bool
	}{
		{"gofmt file name", gofmtFinding, "a.go", "a.go:1:1: file is not gofmted with -s", true},
		{"gofmt syntax error", gofmtFinding, "a.go:3:1: expected declaration", "a.go:3:1: expected declaration", true},
		{"gocyclo", cycloFinding, "16 check (*Server).Serve download/download.go:22:1", "download/download.go:22:1: cyclomatic complexity 16 of function (*Server).Serve is high (> 15)", true},
		{"gocyclo summary", cycloFinding, "Average: 2.1", "", false},
		{"vet package header", vetFinding, "# github.com/foo/bar", "", false},
		{"vet finding", vetFinding, "a.go:10:2: fmt.Printf format %s has arg", "a.go:10:2: fmt.Printf format %s has arg", true},
		{"vet type error", vetFinding, "vet: ./a.go:3:23: undefined: x", "./a.go:3:23: undefined: x", true},
		{"continuation line", issueFinding, "\tgo get example.com/x", "\tgo get example.com/x", false},
	}
	for _, tt := range cases {
		got, ok := tt.parse(tt.line)
		if ok != tt.wantOK || (ok && got != tt.want) {
			t.Errorf("%s: parse(%q) = %q, %v; want %q, %v", tt.name, tt.line, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestGoFiles(t *testing.T) {
	files, skipped, err := GoFiles("testdata/testfiles/")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"testdata/testfiles/a.go", "testdata/testfiles/b.go", "testdata/testfiles/c.go", "testdata/testfiles/d.go"}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("GoFiles(%q) = %v, want %v", "testdata/testfiles/", files, want)
	}

	wantSkipped := []string{"testdata/testfiles/a.pb.go", "testdata/testfiles/a.pb.gw.go"}
	if !reflect.DeepEqual(skipped, wantSkipped) {
		t.Errorf("GoFiles(%q) skipped = %v, want %v", "testdata/testfiles/", skipped, wantSkipped)
	}
}

// TestGoFilesFromModuleRoot grades "." as the CLI does by default. Skipped
// directories must be left out without a leading "/" in the path.
func TestGoFilesFromModuleRoot(t *testing.T) {
	t.Chdir("testdata/testfiles")
	files, _, err := GoFiles(".")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.go", "b.go", "c.go", "d.go"}
	if !reflect.DeepEqual(files, want) {
		t.Errorf("GoFiles(\".\") = %v, want %v", files, want)
	}
}

var runToolTests = []struct {
	name      string
	dir       string
	filenames []string
	tool      tool
	percent   float64
	failed    []FileSummary
}{
	{
		"go vet",
		"testdata/testfiles",
		[]string{"testdata/testfiles/a.go", "testdata/testfiles/b.go", "testdata/testfiles/c.go", "testdata/testfiles/d.go"},
		tool{name: "go vet", command: []string{"go", "vet"}, typeChecked: true, parse: vetFinding},
		1,
		[]FileSummary{},
	},
	{
		"staticcheck",
		"testdata/testfiles/",
		[]string{"testdata/testfiles/a.go", "testdata/testfiles/b.go", "testdata/testfiles/c.go", "testdata/testfiles/d.go"},
		tool{name: "staticcheck", command: []string{"staticcheck", "-checks=all,-ST*"}, typeChecked: true},
		0.75,
		[]FileSummary{
			{
				Filename: "testdata/testfiles/d.go", FileURL: "",
				Errors: []Error{
					{LineNumber: 8, ErrorString: " func foo is unused (U1000)"},
					{LineNumber: 10, ErrorString: " should use time.Until instead of t.Sub(time.Now()) (S1024)"}},
			},
		},
	},
}

func TestRunTool(t *testing.T) {
	for _, tt := range runToolTests {
		f, fs, err := runTool(tt.dir, tt.filenames, tt.tool)
		if err != nil {
			t.Fatalf("[%s] %v", tt.name, err)
		}
		if f != tt.percent {
			t.Errorf("[%s] runTool percent = %f, want %f", tt.name, f, tt.percent)
		}
		if !reflect.DeepEqual(fs, tt.failed) {
			t.Errorf("[%s] runTool failed = %#v, want %v", tt.name, fs, tt.failed)
		}
	}
}

// TestRunToolChunksFileLists puts the one unformatted file past the first
// chunk, so it is only found if every chunk runs.
func TestRunToolChunksFileLists(t *testing.T) {
	dir := t.TempDir()
	var filenames []string
	for i := range fileChunk + 1 {
		body := "package chunk\n"
		if i == fileChunk {
			body = "package   chunk\n"
		}
		path := filepath.Join(dir, fmt.Sprintf("f%03d.go", i))
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		filenames = append(filenames, path)
	}

	pct, failed, err := runTool(dir, filenames, tool{name: "gofmt", command: []string{"gofmt", "-s", "-l"}, perFile: true, parse: gofmtFinding})
	if err != nil {
		t.Fatal(err)
	}
	if len(failed) != 1 || filepath.Base(failed[0].Filename) != "f200.go" {
		t.Fatalf("failed = %#v, want only f200.go", failed)
	}
	if want := float64(fileChunk) / float64(fileChunk+1); pct != want {
		t.Errorf("percent = %v, want %v", pct, want)
	}
}

// TestExecReturnsAfterTimeout runs a tool whose child outlives it and holds
// its output open, as the compiler under go vet can. exec must return soon
// after the timeout instead of waiting for the child.
func TestExecReturnsAfterTimeout(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs sh")
	}
	defer func(timeout, delay time.Duration) { toolTimeout, waitDelay = timeout, delay }(toolTimeout, waitDelay)
	toolTimeout, waitDelay = 100*time.Millisecond, 100*time.Millisecond

	start := time.Now()
	_, err := tool{name: "sleeper"}.exec("", []string{"sh", "-c", "sleep 30 & sleep 30"})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Errorf("exec error = %v, want a timeout", err)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("exec returned after %s, want about %s", elapsed, toolTimeout+waitDelay)
	}
}

func TestRunToolSkipsLargeRepos(t *testing.T) {
	pct, failed, err := runTool("", []string{"a.go", "b.go"}, tool{name: "absent", command: []string{"grc-no-such-tool"}, maxFiles: 1})
	if err != nil || pct != 1 || len(failed) != 0 {
		t.Errorf("runTool = %v, %v, %v; want 1, no findings, no error", pct, failed, err)
	}
}

func TestScore(t *testing.T) {
	dir := t.TempDir()
	one := filepath.Join(dir, "one.go")
	if err := os.WriteFile(one, []byte("package one\n\nvar x = 1\n\nvar y = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	errs := func(n int) []FileSummary {
		return []FileSummary{{Filename: one, Errors: make([]Error, n)}}
	}

	cases := []struct {
		name      string
		filenames []string
		failed    []FileSummary
		want      float64
	}{
		{"files pass or fail whole", []string{"a.go", "b.go", "c.go", "d.go"}, errs(1), 0.75},
		{"one file scores by line", []string{one}, errs(1), 0.8},
		{"more findings than lines", []string{one}, errs(9), 0},
	}
	for _, tt := range cases {
		got, err := score(tt.filenames, tt.failed)
		if err != nil || got != tt.want {
			t.Errorf("%s: score = %v, %v; want %v", tt.name, got, err, tt.want)
		}
	}
}

func TestMakeFilename(t *testing.T) {
	cases := []struct {
		fn   string
		want string
	}{
		{"/github.com/foo/bar/baz.go", "bar/baz.go"},
	}

	for _, tt := range cases {
		if got := makeFilename(tt.fn); got != tt.want {
			t.Errorf("makeFilename(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}
}

func TestFileURL(t *testing.T) {
	cases := []struct {
		fn   string
		want string
	}{
		{"/github.com/foo/testrepo@v0.1.0/bar/baz.go", "https://github.com/foo/testrepo/blob/v0.1.0/bar/baz.go"},
		{"/github.com/foo/testrepo@v0.0.0-20211126063219-a5e10ccf946a/bar/baz.go", "https://github.com/foo/testrepo/blob/a5e10ccf946a/bar/baz.go"},
		{"/github.com/foo/testrepo@v20.10.11+incompatible/bar/baz.go", "https://github.com/foo/testrepo/blob/v20.10.11/bar/baz.go"},
		{"/github.com/foo/testrepo@v0.1.0-alpha/bar/baz.go", "https://github.com/foo/testrepo/blob/v0.1.0-alpha/bar/baz.go"},
	}

	for _, tt := range cases {
		if got := fileURL(tt.fn); got != tt.want {
			t.Errorf("fileURL(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}

}

func TestDisplayFilename(t *testing.T) {
	cases := []struct {
		fn   string
		want string
	}{
		{"foo@v0.1.0/bar/baz.go", "bar/baz.go"},
		{"foo@v0.1.0/a/b/c/d/baz.go", "a/b/c/d/baz.go"},
	}

	for _, tt := range cases {
		if got := displayFilename(tt.fn); got != tt.want {
			t.Errorf("displayFilename(%q) = %q, want %q", tt.fn, got, tt.want)
		}
	}
}
