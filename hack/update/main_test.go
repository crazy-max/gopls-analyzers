package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestGoplsAnalyzerPackages(t *testing.T) {
	// Review additions here even when we decide not to bundle them.
	known := []string{
		"deprecated", "embeddirective", "errorsastypeshadow", "fillreturns",
		"fillstruct", "fillswitch", "infertypeargs", "maprange", "nonewvars",
		"noresultvalues", "ptrtoerror", "recursiveiter", "simplifycompositelit",
		"simplifyrange", "simplifyslice", "unusedfunc", "unusedparams",
		"unusedvariable", "writestring", "yield",
	}
	data, err := os.ReadFile("../../internal/gopls/ANALYZERS")
	if err != nil {
		t.Fatal(err)
	}
	upstream := strings.Fields(string(data))
	for _, name := range upstream {
		if !slices.Contains(known, name) {
			t.Errorf("new gopls analyzer package %q", name)
		}
	}
	for _, name := range known {
		if !slices.Contains(upstream, name) {
			t.Errorf("removed gopls analyzer package %q", name)
		}
	}
}
