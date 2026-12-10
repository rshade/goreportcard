package check

import (
	"fmt"
	"strconv"
	"strings"
)

// cycloLimit is the cyclomatic complexity above which a function is reported.
const cycloLimit = 15

// GoCyclo is the check for the go cyclo command
type GoCyclo struct {
	Dir       string
	Filenames []string
}

// Name returns the name of the display name of the command
func (g GoCyclo) Name() string {
	return "gocyclo"
}

// Weight returns the weight this check has in the overall average
func (g GoCyclo) Weight() float64 {
	return .10
}

// Percentage returns the percentage of .go files with no function over the
// complexity limit
func (g GoCyclo) Percentage() (float64, []FileSummary, error) {
	return runTool(g.Dir, g.Filenames, tool{
		name:    "gocyclo",
		command: []string{"gocyclo", "-over", strconv.Itoa(cycloLimit)},
		perFile: true,
		parse:   cycloFinding,
	})
}

// cycloFinding converts gocyclo output into the shared finding format.
// v0.6 prints "<complexity> <package> <function> <file:line:column>".
func cycloFinding(line string) (string, bool) {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return "", false
	}
	complexity := fields[0]
	if _, err := strconv.Atoi(complexity); err != nil {
		return "", false
	}
	pos := fields[len(fields)-1]
	name := fields[1]
	if len(fields) >= 4 {
		name = fields[2]
	}
	if !issueLine.MatchString(pos + ": ") {
		return "", false
	}
	return fmt.Sprintf("%s: cyclomatic complexity %s of function %s is high (> %d)", pos, complexity, name, cycloLimit), true
}

// Description returns the description of GoCyclo
func (g GoCyclo) Description() string {
	return fmt.Sprintf(`<a href="https://github.com/fzipp/gocyclo">Gocyclo</a> calculates cyclomatic complexities of functions in Go source code.

The cyclomatic complexity of a function is calculated according to the following rules:

1 is the base complexity of a function
+1 for each 'if', 'for', 'case', '&&' or '||'

Go Report Card warns on functions with cyclomatic complexity > %d.`, cycloLimit)
}
