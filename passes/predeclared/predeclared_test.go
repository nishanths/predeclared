package predeclared

import (
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	run := func(t *testing.T, setup func(), patterns ...string) {
		t.Helper()
		resetFlags()
		setup()
		analysistest.Run(t, filepath.Join(testdata, "analysis"), Analyzer, patterns...)
	}

	run(t, func() { fModes = modeSet{declare, shadow} }, "test/analysis/foo")
	run(t, func() { fModes = modeSet{declare, shadow} }, "test/analysis/testfiles")
	run(t, func() { fModes = modeSet{declare, shadow}; fField = true }, "test/analysis/field")
	run(t, func() { fModes = modeSet{declare, shadow}; fPkgLevel = true }, "test/analysis/pkglevel")
	run(t, func() { fModes = modeSet{declare, shadow}; fIgnore = "complex,print,max,len" }, "test/analysis/ign")
	run(t, func() { fModes = modeSet{declare, shadow}; fField = true }, "test/analysis/syncmap")
	run(t, func() {}, "test/analysis/readmedoc/...")
}
