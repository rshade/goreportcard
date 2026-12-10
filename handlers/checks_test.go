package handlers

import "testing"

var dirNameTests = []struct {
	url  string
	ver  string
	want string
}{
	{"github.com/foo/bar", "v0.1.0", "_repos/src/github.com/foo/bar@v0.1.0"},
}

func TestDirName(t *testing.T) {
	for _, tt := range dirNameTests {
		if got := dirName(tt.url, tt.ver); got != tt.want {
			t.Errorf("dirName(%q, %q) = %q, want %q", tt.url, tt.ver, got, tt.want)
		}
	}
}

// TestNewChecksRespRejectsInvalidPaths checks that a path the proxy would
// resolve with ".." is refused before any download, cache key, or directory
// is built from it.
func TestNewChecksRespRejectsInvalidPaths(t *testing.T) {
	for _, repo := range []string{"evil.example/a/../../../../rsc.io/quote", "../x"} {
		if _, err := newChecksResp(nil, repo, false); err == nil {
			t.Errorf("newChecksResp(%q) succeeded, want an invalid module path error", repo)
		}
	}
}
