package analysis

import (
	"testing"

	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/klarerrs"
	"github.com/klarlanguage/klar/internal/target"
	"github.com/klarlanguage/klar/internal/version"
	"github.com/klarlanguage/klar/pkg/parser"
)

// TODO: The bootstrapped modules need to be loaded, so the typechecker
// can't run in tests.

var testModule = NewModule(
	"testModule", "/testModule", []string{"x, y"},
	version.Version{}, []target.Target{target.Unknown},
)

func AnalyzeString(t *testing.T, s string) *Checker {
	t.Helper()
	prog, syntaxErrs := parser.ParseString(s)
	if len(syntaxErrs) > 0 {
		t.Errorf("input failed to parse:")
		printErrors(t, syntaxErrs)
	}
	c := NewChecker(testModule, map[string]*ast.Program{"main.klar": prog}, nil)
	c.Check()
	return c
}

func printErrors(t *testing.T, errs []*klarerrs.Error) {
	t.Helper()
	for _, err := range errs {
		t.Errorf("\t%s", err.Error())
	}
}
