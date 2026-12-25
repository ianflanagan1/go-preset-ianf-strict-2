package main_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ianflanagan1/go-preset-ianf-strict-2/ianfstrict2"
)

// TestEveryAnalyzerReportsWhenTheProgramRunsAsGoVetsVettool builds the
// program, runs it as go vet's vettool, as the analyze task does, on a
// fixture that breaks one guardrail of each analyzer, and expects a report from
// every one.
func TestEveryAnalyzerReportsWhenTheProgramRunsAsGoVetsVettool(t *testing.T) {
	vettool := filepath.Join(t.TempDir(), "go-preset-ianf-strict-2-with-test-files")
	var buildOutput bytes.Buffer
	build := exec.CommandContext(t.Context(), "go", "build", "-o", vettool, ".")
	build.Stdout = &buildOutput
	build.Stderr = &buildOutput
	if err := build.Run(); err != nil {
		t.Fatalf("building the program: %v\n%s", err, buildOutput.String())
	}

	vet := exec.CommandContext(t.Context(), "go", "vet", "-vettool="+vettool, "-json", ".")
	vet.Dir = filepath.Join("..", "..", "ianfstrict2", "testdata", "fixture")
	// The fixture is a module of its own, outside the workspace.
	vet.Env = append(os.Environ(), "GOWORK=off")
	var vetErrors bytes.Buffer
	vet.Stderr = &vetErrors
	out, err := vet.Output()
	if err != nil {
		t.Fatalf("running go vet with the program: %v\n%s", err, vetErrors.String())
	}

	// go vet -json prints, for each package, each analyzer's diagnostics.
	var reports map[string]map[string][]json.RawMessage
	if err := json.Unmarshal(out, &reports); err != nil {
		t.Fatalf("reading go vet's JSON: %v\n%s", err, out)
	}
	byAnalyzer := reports["example.com/fixture"]
	for _, a := range ianfstrict2.AnalyzersWithTestFiles() {
		if len(byAnalyzer[a.Name]) == 0 {
			t.Errorf("%s reported nothing on the fixture under go vet", a.Name)
		}
	}
}
