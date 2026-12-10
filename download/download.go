// Package download fetches modules from the Go module proxy.
package download

import (
	"fmt"
	"strings"

	"golang.org/x/mod/module"
)

// CheckModulePath returns an error unless path is a valid module path, which
// is safe to use as a directory under reposDir. The module proxy resolves
// "../" in a path while the filesystem resolves it from reposDir, so a path
// with ".." could download one module and name a directory outside reposDir.
func CheckModulePath(path string) error {
	if strings.Contains(path, "..") {
		return fmt.Errorf("invalid module path %q: contains \"..\"", path)
	}
	if err := module.CheckPath(path); err != nil {
		return fmt.Errorf("invalid module path: %w", err)
	}
	return nil
}

// Clean trims any URL parts, like the scheme or username, that might be present
// in a user-submitted URL
func Clean(path string) string {
	return trimUsername(trimScheme(path))
}

// trimScheme removes a scheme (e.g. https://) from the URL for more
// convenient pasting from browsers.
func trimScheme(repo string) string {
	schemeSep := "://"
	schemeSepIdx := strings.Index(repo, schemeSep)
	if schemeSepIdx > -1 {
		return repo[schemeSepIdx+len(schemeSep):]
	}

	return repo
}

// trimUsername removes the username for a URL, if it is present
func trimUsername(repo string) string {
	usernameSep := "@"
	usernameSepIdx := strings.Index(repo, usernameSep)
	if usernameSepIdx > -1 {
		return repo[usernameSepIdx+len(usernameSep):]
	}

	return repo
}
