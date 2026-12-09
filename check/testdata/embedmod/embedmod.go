// Package embedmod embeds a file from its testdata directory.
package embedmod

import _ "embed"

// Greeting is read from testdata at build time.
//
//go:embed testdata/greeting.txt
var Greeting string
