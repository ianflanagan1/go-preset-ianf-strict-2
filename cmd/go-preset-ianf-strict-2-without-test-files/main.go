// Command go-preset-ianf-strict-2-without-test-files runs, in one program,
// the analyzers of go-preset-ianf-strict-2 that leave out test files. Run it with
// -test=false on the pattern ./... to read the module's own packages without
// their test files.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/ianflanagan1/go-preset-ianf-strict-2/ianfstrict2"
)

func main() {
	multichecker.Main(ianfstrict2.AnalyzersWithoutTestFiles()...)
}
