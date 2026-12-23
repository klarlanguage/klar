package klar

import (
	"fmt"

	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/lexer"
	"github.com/klarlanguage/klar/internal/ranges"
	"github.com/sanity-io/litter"
)

func Hover(pos lexer.Position, f File) (markdown string, rang ranges.Range, err error) {
	c := ast.ClosestChild(f.KlarAST(), pos)
	if c == nil {
		return
	}
	return fmt.Sprintf(
		"**%T** at %s\n\n---\n\n```go\n%s\n```",
		c.Node(), c.Node().GetRange(), litter.Sdump(c.Node()),
	), c.Node().GetRange(), nil
}
