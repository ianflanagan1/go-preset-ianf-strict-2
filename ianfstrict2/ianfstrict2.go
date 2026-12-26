// Package ianfstrict2 is the ianf-strict-2 setup as Go code: the analyzers of
// the addons that code-rulebook's go-preset-ianf-strict-2 addon includes,
// directly or through another addon, so that each runs once in a project
// however many addons require it. It holds no check of its own.
//
// The analyzers that only report are split by how they load packages, since
// one program loads them one way: one function for each program. The
// analyzers that fix every report they make have a program of their own,
// which a project's fix task runs with its fixes applied and its fix:check
// task runs without them: applied, a report without a fix would be dropped
// unseen.
// Each analyzer is in exactly one of the programs.
package ianfstrict2

import (
	"golang.org/x/tools/go/analysis"

	"github.com/ianflanagan1/go-analyzer-no-boolean-parameters-or-fields/nobooleanparametersorfields"
	"github.com/ianflanagan1/go-analyzer-no-concrete-type-assertions-on-open-interfaces/noconcretetypeassertionsonopeninterfaces"
	"github.com/ianflanagan1/go-analyzer-no-default-arms/nodefaultarms"
	"github.com/ianflanagan1/go-analyzer-no-embedded-fields/noembeddedfields"
	"github.com/ianflanagan1/go-analyzer-no-escape-hatches/noescapehatches"
	"github.com/ianflanagan1/go-analyzer-no-grouped-parameters/nogroupedparameters"
	"github.com/ianflanagan1/go-analyzer-no-hook-methods/nohookmethods"
	"github.com/ianflanagan1/go-analyzer-no-mixed-struct-roles/nomixedstructroles"
	"github.com/ianflanagan1/go-analyzer-no-package-level-variable-changes/nopackagelevelvariablechanges"
	"github.com/ianflanagan1/go-analyzer-no-package-level-variables/nopackagelevelvariables"
	"github.com/ianflanagan1/go-analyzer-no-result-read-on-failure/noresultreadonfailure"
	"github.com/ianflanagan1/go-analyzer-no-unmarked-sealed-interfaces/nounmarkedsealedinterfaces"
	"github.com/ianflanagan1/go-analyzer-no-unused-errors/nounusederrors"
	"github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function/novalueconstructionoutsideparsefunction"
	"github.com/ianflanagan1/go-analyzer-no-value-mutation/novaluemutation"
	"github.com/ianflanagan1/go-analyzer-no-zero-values/nozerovalues"
	"github.com/ianflanagan1/go-facts-proven-failures/provenfailures"
	"github.com/ianflanagan1/go-facts-struct-roles/structroles"
)

// AnalyzersWithoutTestFiles returns the analyzers that read the project's packages
// without their test files, which aren't part of the program.
func AnalyzersWithoutTestFiles() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		noescapehatches.NewAnalyzer(),
		nopackagelevelvariablechanges.NewAnalyzer(),
	}
}

// AnalyzersWithTestFiles returns the analyzers that read the project's packages with
// their test files. Those built on struct-roles share one instance of it,
// since only one analyzer in a program may register its fact type, and those
// built on proven-failures share one of it, so that it works out its proofs
// once.
func AnalyzersWithTestFiles() []*analysis.Analyzer {
	structrolesAnalyzer := structroles.NewAnalyzer()
	provenfailuresAnalyzer := provenfailures.NewAnalyzer()
	return []*analysis.Analyzer{
		nomixedstructroles.NewAnalyzer(structrolesAnalyzer),
		novalueconstructionoutsideparsefunction.NewAnalyzer(structrolesAnalyzer, provenfailuresAnalyzer),
		novaluemutation.NewAnalyzer(structrolesAnalyzer),
		nobooleanparametersorfields.NewAnalyzer(structrolesAnalyzer),
		nozerovalues.NewAnalyzer(provenfailuresAnalyzer),
		noresultreadonfailure.NewAnalyzer(resultsReadOnFailure()),
		nounmarkedsealedinterfaces.NewAnalyzer(),
		nodefaultarms.NewAnalyzer(),
		nohookmethods.NewAnalyzer(),
		nopackagelevelvariables.NewAnalyzer(),
		noembeddedfields.NewAnalyzer(),
		nounusederrors.NewAnalyzer(),
		noconcretetypeassertionsonopeninterfaces.NewAnalyzer(),
	}
}

// Fixers returns the analyzers that fix every report they make, which read
// the project's packages with their test files. Each one's own tests check
// that every report carries a fix, since a project's fix task runs them with
// their fixes applied and their reports unprinted.
func Fixers() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		nogroupedparameters.NewAnalyzer(),
	}
}
