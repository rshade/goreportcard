package download

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestModuleName(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := r.URL
		switch u.Path {
		case "/github.com/user/module/@latest":
			fmt.Fprintf(w, `{"Version":"v0.1.0","Time":"2019-08-07T08:30:46Z"}`)
			return
		case "/github.com/user/module/@v/v0.1.0.mod":
			fmt.Fprintf(w, `module github.com/user/module`)
			return
		}
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)

	got, err := c.ModuleName("github.com/user/module")
	if err != nil {
		t.Fatal(err)
	}

	want := "github.com/user/module"
	if got != want {
		t.Errorf("got module name = %q, want %q", got, want)
	}
}

func TestLatestVersion(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"Version":"v0.1.0","Time":"2019-08-07T08:30:46Z"}`)
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)

	got, err := c.LatestVersion("github.com/user/module")
	if err != nil {
		t.Fatal(err)
	}

	want := "v0.1.0"
	if got != want {
		t.Errorf("got latest version = %q, want %q", got, want)
	}
}

func TestEnsureGoMod(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/github.com/user/module/@v/v0.1.0.mod" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, "module github.com/user/module\n")
	}))
	defer ts.Close()
	c := NewProxyClient(ts.URL)

	cases := []struct {
		name     string
		existing string
		want     string
	}{
		{"zip without go.mod gets the proxy's", "", "module github.com/user/module\n"},
		{"zip go.mod is kept", "module github.com/user/module\n\ngo 1.22\n", "module github.com/user/module\n\ngo 1.22\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "go.mod")
			if tt.existing != "" {
				if err := os.WriteFile(path, []byte(tt.existing), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			if err := c.ensureGoMod(dir, "github.com/user/module", "v0.1.0"); err != nil {
				t.Fatal(err)
			}

			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("go.mod = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestProxyDownloadRejectsInvalidVersions checks that a version from the
// proxy cannot climb out of the repos directory, and that nothing is
// downloaded for it.
func TestProxyDownloadRejectsInvalidVersions(t *testing.T) {
	var zipRequested bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, ".zip") {
			zipRequested = true
		}
		fmt.Fprint(w, `{"Version":"v1.0.0/../../../tmp/pwn"}`)
	}))
	defer ts.Close()

	c := NewProxyClient(ts.URL)
	_, err := c.ProxyDownload("example.com/m")
	if err == nil {
		t.Fatal("ProxyDownload accepted an invalid version")
	}
	if zipRequested {
		t.Error("ProxyDownload requested the zip for an invalid version")
	}
}
