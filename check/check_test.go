package check

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestRun(t *testing.T) {
	cr, err := Run("testdata/testrepo@v0.1.0")
	if err != nil {
		t.Fatal(err)
	}

	if cr.DidError {
		t.Errorf("a check errored: %+v", cr.Checks)
	}
	if cr.Issues != 2 {
		t.Errorf("got cr.Issues = %d, want %d", cr.Issues, 2)
	}
}

func TestRunEmbedsFromTestdata(t *testing.T) {
	cr, err := Run("testdata/embedmod")
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range cr.Checks {
		if s.Error != "" || s.Percentage != 1 {
			t.Errorf("%s = %v%% (error %q), want 100%%", s.Name, s.Percentage*100, s.Error)
		}
	}
}

// TestRunSkipsWithoutModifying grades a module whose testdata, third_party,
// and generated files hold findings. None may count, and Run must leave the
// tree as it found it.
func TestRunSkipsWithoutModifying(t *testing.T) {
	dir := t.TempDir()
	unused := "package %s\n\nfunc unused() {}\n"
	writeFiles(t, dir, map[string]string{
		"go.mod":                   "module example.com/skips\n\ngo 1.22\n",
		"LICENSE":                  "Fixture license.\n",
		"skips.go":                 "// Package skips is graded.\npackage skips\n\n// Answer is used.\nfunc Answer() int { return 42 }\n",
		"skips.pb.go":              fmt.Sprintf(unused, "skips"),
		"third_party/tp/tp.go":     fmt.Sprintf(unused, "tp"),
		"Godeps/gd/gd.go":          fmt.Sprintf(unused, "gd"),
		"testdata/td/td.go":        fmt.Sprintf(unused, "td"),
		"_examples/ex/ex.go":       fmt.Sprintf(unused, "ex"),
		"testdata/td/data.txt":     "data\n",
		"third_party/tp/README.md": "vendored\n",
	})
	before := tree(t, dir)

	cr, err := Run(dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, s := range cr.Checks {
		if s.Error != "" || s.Percentage != 1 {
			t.Errorf("%s = %v%% (error %q), want 100%%", s.Name, s.Percentage*100, s.Error)
		}
	}
	if after := tree(t, dir); !reflect.DeepEqual(after, before) {
		t.Errorf("Run changed the tree:\nbefore %v\nafter  %v", before, after)
	}
}

// TestRunWhenPackagesDoNotLoad checks that type-checking tools report an
// error and stay out of the average when the packages cannot load. A missing
// dependency would otherwise be graded as a finding in the importing file.
func TestRunWhenPackagesDoNotLoad(t *testing.T) {
	graded := "// Package a is graded.\npackage a\n\n// Answer is used.\nfunc Answer() int { return 42 }\n"
	cases := []struct {
		name  string
		files map[string]string
	}{
		{"no go.mod", map[string]string{"a.go": graded}},
		{"missing dependency", map[string]string{
			"go.mod": "module example.com/a\n\ngo 1.22\n",
			"a.go":   graded,
			"b.go":   "package a\n\nimport \"example.com/absent/dep\"\n\n// Dep is from a module go.mod does not require.\nvar Dep = dep.Value\n",
		}},
		{"missing test dependency", map[string]string{
			"go.mod":    "module example.com/a\n\ngo 1.22\n",
			"a.go":      graded,
			"a_test.go": "package a\n\nimport (\n\t\"testing\"\n\n\t\"example.com/absent/testdep\"\n)\n\nfunc TestAnswer(t *testing.T) { testdep.Check(t, Answer()) }\n",
		}},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			tt.files["LICENSE"] = "Fixture license.\n"
			writeFiles(t, dir, tt.files)

			cr, err := Run(dir)
			if err != nil {
				t.Fatal(err)
			}

			if !cr.DidError {
				t.Error("DidError = false, want true")
			}
			for _, s := range cr.Checks {
				typeChecked := s.Name == "go_vet" || s.Name == "staticcheck" || s.Name == "ineffassign"
				if typeChecked && s.Error == "" {
					t.Errorf("%s graded packages that do not load: %+v", s.Name, s.FileSummaries)
				}
				if !typeChecked && s.Error != "" {
					t.Errorf("%s errored: %s", s.Name, s.Error)
				}
			}
			if cr.Average != 1 {
				t.Errorf("Average = %v, want 1: errored checks must not count", cr.Average)
			}
		})
	}
}

// TestIneffAssignFromRelativeDir grades a module by a relative path, as the
// CLI and the server do. ineffassign prints absolute paths, which must still
// match the graded filenames.
func TestIneffAssignFromRelativeDir(t *testing.T) {
	parent := t.TempDir()
	writeFiles(t, filepath.Join(parent, "m"), map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.22\n",
		"m.go":   "package m\n\n// Twice assigns x twice.\nfunc Twice() int {\n\tx := 1\n\tx = 2\n\treturn x\n}\n",
	})
	t.Chdir(parent)
	files, _, err := GoFiles("m")
	if err != nil {
		t.Fatal(err)
	}

	pct, failed, err := IneffAssign{Dir: "m", Filenames: files}.Percentage()
	if err != nil {
		t.Fatal(err)
	}
	if pct == 1 || len(failed) != 1 {
		t.Errorf("ineffassign = %v%% with findings %+v, want the finding in m.go", pct*100, failed)
	}
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func tree(t *testing.T, dir string) []string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(dir, func(path string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		paths = append(paths, rel)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return paths
}
