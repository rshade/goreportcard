package check

import (
	"fmt"
	"os"
)

// reviveConfig is revive's default configuration. Passing it with -config
// stops revive from reading a revive.toml from the graded module, which could
// switch every rule off.
const reviveConfig = `enableDefaultRules = true
confidence = 0.8
severity = "warning"
`

// Revive is the linter check. It replaces the archived golint.
type Revive struct {
	Dir       string
	Filenames []string
}

// Name returns the display name of the check
func (g Revive) Name() string {
	return "revive"
}

// Weight returns the weight this check has in the overall average
func (g Revive) Weight() float64 {
	return .10
}

// Percentage returns the percentage of .go files that pass revive
func (g Revive) Percentage() (float64, []FileSummary, error) {
	config, err := writeTemp("grc-revive-*.toml", reviveConfig)
	if err != nil {
		return 0, []FileSummary{}, fmt.Errorf("revive: %w", err)
	}
	defer os.Remove(config)

	return runTool(g.Dir, g.Filenames, tool{
		name:    "revive",
		command: []string{"revive", "-config", config},
	})
}

// Description returns the description of Revive
func (g Revive) Description() string {
	return `<a href="https://github.com/mgechev/revive">Revive</a> lints Go source code. It replaces the archived golint.`
}

// writeTemp writes body to a new temporary file and returns its path.
func writeTemp(pattern, body string) (string, error) {
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}
