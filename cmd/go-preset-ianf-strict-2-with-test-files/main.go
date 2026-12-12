// Command go-preset-ianf-strict-2-with-test-files runs, in one program, the
// analyzers of go-preset-ianf-strict-2 that read test files too, which loads the packages
// once for all of them. Run it as go vet's vettool, go vet -vettool=<binary>
// ./..., to read the module's own packages, test files among them: go vet
// keeps each package's results and facts in the Go build cache, so the
// dependencies that struct-roles reads for facts are analysed again only when
// they change. multichecker.Main runs it that way when go vet passes it a
// .cfg file.
package main

import (
	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/ianflanagan1/go-preset-ianf-strict-2/ianfstrict2"
)

func main() {
	multichecker.Main(ianfstrict2.AnalyzersWithTestFiles()...)
}
