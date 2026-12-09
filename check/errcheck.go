package check

// ErrCheck is the check for the errcheck command
type ErrCheck struct {
	Dir       string
	Filenames []string
}

// Name returns the name of the display name of the command
func (c ErrCheck) Name() string {
	return "errcheck"
}

// Weight returns the weight this check has in the overall average
func (c ErrCheck) Weight() float64 {
	return .15
}

// Percentage returns the percentage of .go files that pass errcheck
func (c ErrCheck) Percentage() (float64, []FileSummary, error) {
	return runTool(c.Dir, c.Filenames, tool{
		name:        "errcheck",
		command:     []string{"errcheck"},
		typeChecked: true,
	})
}

// Description returns the description of errcheck
func (c ErrCheck) Description() string {
	return `<a href="https://github.com/kisielk/errcheck">errcheck</a> finds unchecked errors in go programs`
}
