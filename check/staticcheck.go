package check

// Staticcheck is the check for the staticcheck command
type Staticcheck struct {
	Dir       string
	Filenames []string
}

// Name returns the name of the display name of the command
func (g Staticcheck) Name() string {
	return "staticcheck"
}

// Weight returns the weight this check has in the overall average
func (g Staticcheck) Weight() float64 {
	return 0.15
}

// Percentage returns the percentage of .go files that pass staticcheck
func (g Staticcheck) Percentage() (float64, []FileSummary, error) {
	// Style checks (ST*) overlap with revive, so staticcheck covers bugs,
	// simplifications, and unused code.
	return runTool(g.Dir, g.Filenames, tool{
		name:        "staticcheck",
		command:     []string{"staticcheck", "-checks=all,-ST*"},
		typeChecked: true,
	})
}

// Description returns the description of Staticcheck
func (g Staticcheck) Description() string {
	return `<a href="https://staticcheck.io">Staticcheck</a> finds bugs, performance issues, and more`
}
