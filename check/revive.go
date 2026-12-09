package check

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
	return runTool(g.Dir, g.Filenames, tool{
		name:    "revive",
		command: []string{"revive"},
	})
}

// Description returns the description of Revive
func (g Revive) Description() string {
	return `<a href="https://github.com/mgechev/revive">Revive</a> lints Go source code. It replaces the archived golint.`
}
