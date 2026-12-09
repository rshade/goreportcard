package check

import "strings"

// GoVet is the check for the go vet command
type GoVet struct {
	Dir       string
	Filenames []string
}

// Name returns the name of the display name of the command
func (g GoVet) Name() string {
	return "go_vet"
}

// Weight returns the weight this check has in the overall average
func (g GoVet) Weight() float64 {
	return .30
}

// Percentage returns the percentage of .go files that pass go vet
func (g GoVet) Percentage() (float64, []FileSummary, error) {
	return runTool(g.Dir, g.Filenames, tool{
		name:        "go vet",
		command:     []string{"go", "vet"},
		typeChecked: true,
		parse:       vetFinding,
	})
}

// vetFinding reads go vet output. Type errors carry a "vet: " prefix.
func vetFinding(line string) (string, bool) {
	return issueFinding(strings.TrimPrefix(line, "vet: "))
}

// Description returns the description of go vet
func (g GoVet) Description() string {
	return `<code>go vet</code> examines Go source code and reports suspicious constructs, such as Printf calls whose arguments do not align with the format string.`
}
