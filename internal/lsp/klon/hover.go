package klon

import (
	"github.com/klarlanguage/klar/internal/lexer"
	"github.com/klarlanguage/klar/internal/ranges"
	"github.com/klarlanguage/klar/pkg/klon/ast"
)

func Hover(pos lexer.Position, d *ast.Document) (markdown string, rang ranges.Range, err error) {
	return
}
