package download

import "testing"

func TestClean(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"github.com/foo/bar", "github.com/foo/bar"},
		{"https://github.com/foo/bar", "github.com/foo/bar"},
		{"https://user@github.com/foo/bar", "github.com/foo/bar"},
		{"github.com/foo/bar/v2", "github.com/foo/bar/v2"},
		{"https://github.com/foo/bar/v2", "github.com/foo/bar/v2"},
		{"https://user@github.com/foo/bar/v2", "github.com/foo/bar/v2"},
	}

	for _, tt := range cases {
		got := Clean(tt.path)

		if got != tt.want {
			t.Errorf("Clean(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}

func TestCheckModulePath(t *testing.T) {
	cases := []struct {
		path  string
		valid bool
	}{
		{"github.com/foo/bar", true},
		{"github.com/Foo/Bar", true},
		{"gopkg.in/yaml.v3", true},
		{"rsc.io/quote/v3", true},
		// The proxy resolves these to rsc.io/quote, but joined to reposDir
		// they name a directory outside it.
		{"evil.example/a/../../../../rsc.io/quote", false},
		{"github.com/foo/../../rsc.io/quote", false},
		{"../rsc.io/quote", false},
		{"/etc/passwd", false},
		{"github.com/foo/bar/", false},
		// Valid for the go command, but rejected so that the check stays a
		// plain ".." test. Such paths do not occur in practice.
		{"x..y/z", false},
		{"", false},
	}
	for _, tt := range cases {
		if err := CheckModulePath(tt.path); (err == nil) != tt.valid {
			t.Errorf("CheckModulePath(%q) = %v, want valid %v", tt.path, err, tt.valid)
		}
	}
}
