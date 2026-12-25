package ianfstrict2_test

import (
	"os"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"

	"github.com/ianflanagan1/go-preset-ianf-strict-2/ianfstrict2"
)

// TestEveryAnalyzerWithoutTestFilesRunsInOneProgramAndReports runs the
// analyzers that leave out test files together, as their command does, on a
// fixture that breaks one guardrail of each, and expects a report from every one.
func TestEveryAnalyzerWithoutTestFilesRunsInOneProgramAndReports(t *testing.T) {
	expectEveryAnalyzerReports(t, ianfstrict2.AnalyzersWithoutTestFiles(), withoutTestFiles)
}

// TestEveryAnalyzerWithTestFilesRunsInOneProgramAndReports runs the analyzers
// that read test files too together, as their command does, on a fixture
// that breaks one guardrail of each, and expects a report from every one.
func TestEveryAnalyzerWithTestFilesRunsInOneProgramAndReports(t *testing.T) {
	expectEveryAnalyzerReports(t, ianfstrict2.AnalyzersWithTestFiles(), withTestFiles)
}

// TestEveryFixerRunsInOneProgramAndReports runs the fixers together, as
// their command does, on a fixture that breaks one guardrail of each, and expects
// a report from every one.
func TestEveryFixerRunsInOneProgramAndReports(t *testing.T) {
	expectEveryAnalyzerReports(t, ianfstrict2.Fixers(), withTestFiles)
}

// TestNoAnalyzerRunsInTwoPrograms expects each analyzer in exactly one of
// the programs, so that none runs twice in a project.
func TestNoAnalyzerRunsInTwoPrograms(t *testing.T) {
	seen := map[string]bool{}
	programs := [][]*analysis.Analyzer{
		ianfstrict2.AnalyzersWithoutTestFiles(),
		ianfstrict2.AnalyzersWithTestFiles(),
		ianfstrict2.Fixers(),
	}
	for _, program := range programs {
		for _, a := range program {
			if seen[a.Name] {
				t.Errorf("%s runs in two programs", a.Name)
			}
			seen[a.Name] = true
		}
	}
}

// testFiles says whether a program loads the fixture with its test files.
type testFiles int

const (
	withoutTestFiles testFiles = iota
	withTestFiles
)

func expectEveryAnalyzerReports(t *testing.T, analyzers []*analysis.Analyzer, files testFiles) {
	t.Helper()
	pkgs, err := packages.Load(&packages.Config{
		Mode:    packages.LoadAllSyntax,
		Context: t.Context(),
		Logf:    nil,
		Dir:     "testdata/fixture",
		// The fixture is a module of its own, outside the workspace.
		Env:        append(os.Environ(), "GOWORK=off"),
		BuildFlags: nil,
		Fset:       nil,
		ParseFile:  nil,
		Tests:      files == withTestFiles,
		Overlay:    nil,
	}, ".")
	if err != nil {
		t.Fatalf("loading the fixture: %v", err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatal("the fixture doesn't build")
	}

	graph, err := checker.Analyze(analyzers, pkgs, &checker.Options{
		Sequential:  false,
		SanityCheck: true,
		FactLog:     nil,
	})
	if err != nil {
		t.Fatalf("running the analyzers together: %v", err)
	}

	reported := map[string]bool{}
	for act := range graph.All() {
		if act.Err != nil {
			t.Errorf("%s on %s: %v", act.Analyzer.Name, act.Package.PkgPath, act.Err)
		}
		if len(act.Diagnostics) > 0 {
			reported[act.Analyzer.Name] = true
		}
	}
	for _, a := range analyzers {
		if !reported[a.Name] {
			t.Errorf("%s reported nothing on the fixture", a.Name)
		}
	}
}
