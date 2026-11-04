// Command predeclared applies the predeclared static analysis to
// the specified Go packages.
package main

import (
	"github.com/nishanths/predeclared/passes/predeclared"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(predeclared.Analyzer)
}
