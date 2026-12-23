package klar

import (
	"github.com/klarlanguage/klar/internal/analysis"
	"github.com/klarlanguage/klar/internal/ast"
)

type File interface {
	KlarAST() *ast.Program
	CheckedModule() *analysis.Module
	KlarModulePath() string
}
