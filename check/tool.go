package check

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// fileChunk bounds the file arguments per run so a large repository does not
// exceed the operating system argument limit.
const fileChunk = 200

// Variables for tests.
var (
	// toolTimeout bounds each run of a tool.
	toolTimeout = 3 * time.Minute
	// waitDelay bounds the wait for output after a timeout kills a tool. Its
	// children, such as the compiler under go vet, are not killed and can
	// hold the output open.
	waitDelay = 5 * time.Second
)

// issueLine matches "file:line:col:" with any message after the third colon.
var issueLine = regexp.MustCompile(`^.+:\d+:\d+:`)

// tool describes one grading program: how to run it and how to read its output.
type tool struct {
	name    string
	command []string
	// perFile tools receive the graded file list. The others run on ./...
	// inside the module, which already skips vendor and testdata.
	perFile bool
	// typeChecked tools need the module's packages to load. When they do not,
	// the check reports an error instead of grading the loader's complaints.
	typeChecked bool
	// maxFiles skips the tool on repositories with more graded files.
	// Zero means no limit.
	maxFiles int
	// parse turns one output line into "file:line:col: message". It returns
	// false for lines that are not findings. Nil means issueFinding.
	parse func(line string) (string, bool)
}

// issueFinding keeps lines that already have the "file:line:col:" form.
func issueFinding(line string) (string, bool) {
	return line, issueLine.MatchString(line)
}

// runTool runs t and scores its findings against the graded filenames.
// Findings in files outside filenames, such as third_party code or generated
// files, are dropped.
func runTool(dir string, filenames []string, t tool) (float64, []FileSummary, error) {
	if t.maxFiles > 0 && len(filenames) > t.maxFiles {
		log.Printf("disabling %s on large repo...", t.name)
		return 1, []FileSummary{}, nil
	}
	if t.typeChecked {
		if err := loadPackages(dir); err != nil {
			return 0, []FileSummary{}, fmt.Errorf("%s did not run: %w", t.name, err)
		}
	}

	var findings []string
	if t.perFile {
		for i := 0; i < len(filenames); i += fileChunk {
			end := min(i+fileChunk, len(filenames))
			args := append(append([]string{}, t.command...), filenames[i:end]...)
			lines, err := t.exec("", args)
			if err != nil {
				return 0, []FileSummary{}, err
			}
			findings = append(findings, lines...)
		}
	} else {
		args := append(append([]string{}, t.command...), "./...")
		lines, err := t.exec(dir, args)
		if err != nil {
			return 0, []FileSummary{}, err
		}
		for _, line := range lines {
			findings = append(findings, inDir(dir, line))
		}
	}

	failed, err := summarize(findings, filenames)
	if err != nil {
		return 0, []FileSummary{}, err
	}
	pct, err := score(filenames, failed)
	return pct, failed, err
}

// exec runs args in workDir (the current directory when empty) and returns
// the findings it printed.
func (t tool) exec(workDir string, args []string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), toolTimeout)
	defer cancel()

	out, err := command(ctx, workDir, args).CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("%s timed out after %s", t.name, toolTimeout)
	}

	parse := t.parse
	if parse == nil {
		parse = issueFinding
	}
	var findings []string
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if finding, ok := parse(line); ok {
			findings = append(findings, finding)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// A non-zero exit with findings is the tool reporting issues: ineffassign
	// exits 3, the others exit 1.
	if err == nil || len(findings) > 0 {
		return findings, nil
	}
	if len(bytes.TrimSpace(out)) > 0 {
		return nil, fmt.Errorf("%s: %s", t.name, tail(out))
	}
	return nil, fmt.Errorf("%s: %w", t.name, err)
}

// command runs args in dir, killed when ctx ends. It returns waitDelay after
// that even if processes the tool started still hold its output open.
func command(ctx context.Context, dir string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.WaitDelay = waitDelay
	return cmd
}

// inDir rewrites a finding printed by a tool that ran inside dir so its
// filename matches the graded filenames, which start with dir. Tools print
// paths relative to dir, or absolute ones, as ineffassign does. os/exec sets
// the tool's PWD to the absolute dir, so the go command keeps the same,
// possibly symlinked, prefix.
func inDir(dir, finding string) string {
	file, rest, _ := strings.Cut(finding, ":")
	if !filepath.IsAbs(file) {
		return filepath.Join(dir, file) + ":" + rest
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return finding
	}
	rel, err := filepath.Rel(abs, file)
	if err != nil || !filepath.IsLocal(rel) {
		return finding
	}
	return filepath.Join(dir, rel) + ":" + rest
}

// loadPackages reports why the packages under dir cannot be type-checked: a
// missing go.mod, a dependency of the code or its tests that cannot be
// downloaded, a missing //go:embed file, or a type error in any file,
// graded or not. -export compiles the packages, which surfaces type errors.
//
// Every package under ./... counts, not only those holding graded files:
// go vet stops at any package that fails to load and reports nothing else,
// and a type-checking tool prints only the type error for a package that
// does not compile. Both are dropped when the file is not graded, so a broken
// third_party package or generated file would otherwise pass the checks
// without analysis.
func loadPackages(dir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), toolTimeout)
	defer cancel()

	const format = `{{with .Error}}{{.}}{{"\n"}}{{end}}{{range .DepsErrors}}{{.}}{{"\n"}}{{end}}`
	out, err := command(ctx, dir, []string{"go", "list", "-e", "-test", "-export", "-f", format, "./..."}).Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
			return fmt.Errorf("packages do not load: %s", tail(exitErr.Stderr))
		}
		return fmt.Errorf("packages do not load: %w", err)
	}
	if len(bytes.TrimSpace(out)) > 0 {
		return fmt.Errorf("packages do not load: %s", tail(out))
	}
	return nil
}

func tail(out []byte) string {
	s := strings.TrimSpace(string(out))
	const limit = 400
	if len(s) <= limit {
		return s
	}
	return s[len(s)-limit:]
}

// summarize groups findings by file, keeping only files in graded.
func summarize(findings, graded []string) ([]FileSummary, error) {
	keep := make(map[string]bool, len(graded))
	for _, fn := range graded {
		keep[filepath.Clean(fn)] = true
	}

	byFile := make(map[string]FileSummary)
	for _, finding := range findings {
		file, _, _ := strings.Cut(finding, ":")
		file = filepath.Clean(file)
		if !keep[file] {
			continue
		}
		name := strings.TrimPrefix(file, "_repos/src")
		display := displayFilename(name)
		fs := byFile[display]
		if fs.Filename == "" {
			fs.Filename = display
			fs.FileURL = fileURL(name)
		}
		if err := fs.AddError(finding); err != nil {
			return nil, err
		}
		byFile[display] = fs
	}

	failed := make([]FileSummary, 0, len(byFile))
	for _, fs := range byFile {
		failed = append(failed, fs)
	}
	sort.Slice(failed, func(i, j int) bool {
		return failed[i].Filename < failed[j].Filename
	})
	return failed, nil
}

// score returns the share of passing files. For a single file it is the share
// of lines without a finding.
func score(filenames []string, failed []FileSummary) (float64, error) {
	if len(filenames) == 0 {
		return 0, fmt.Errorf("no files")
	}
	if len(filenames) > 1 {
		return float64(len(filenames)-len(failed)) / float64(len(filenames)), nil
	}

	lc, err := lineCount(filenames[0])
	if err != nil {
		return 0, err
	}
	if lc == 0 {
		return 1, nil
	}
	var issues int
	if len(failed) != 0 {
		issues = min(len(failed[0].Errors), lc)
	}
	return float64(lc-issues) / float64(lc), nil
}
