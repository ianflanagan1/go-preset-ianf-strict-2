// Command go-preset-ianf-strict-2-fixers runs, in one program, the analyzers
// of go-preset-ianf-strict-2 that fix every report they make. Run it on the
// pattern ./... to report on the module's own packages, test files among
// them, and add -fix to write the fixes in place without reporting.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/ianflanagan1/go-preset-ianf-strict-2/ianfstrict2"
)

func main() {
	multichecker.Main(ianfstrict2.Fixers()...)
}
