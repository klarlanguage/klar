package lsp

import (
	"fmt"

	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/pkg/lsp"
	"github.com/klarlanguage/klar/pkg/lsp/rpc"
	"github.com/sanity-io/litter"
)

func (s *Server) hover(id rpc.ID, params lsp.HoverParams) {
	filePath := StripScheme(params.TextDocument.Uri)
	f := s.fs.Files[filePath]
	if f.PosMapper == nil {
		f.makePositionMap()
	}
	// Response: [lsp.Hover] | null
	if !f.IsKlar() {
		s.sendResponse(nil, id)
		return
	}
	pos := s.toASTPosition(params.Position, filePath)
	c := ast.ClosestChild(f.Klar.AST, pos)
	if c == nil {
		s.sendResponse(nil, id)
		return
	}
	s.sendResponse(lsp.Hover{
		Range: new(s.toLSPRange(c.Node().GetRange(), filePath)),
		Contents: rpc.Union3[lsp.MarkupContent, lsp.MarkedString, []lsp.MarkedString]{
			lsp.MarkupContent{
				Kind: lsp.MarkupMarkdown,
				Value: fmt.Sprintf(
					"**%T** at %s\n\n---\n\n```go\n%s\n```",
					c.Node(), c.Node().GetRange(), litter.Sdump(c.Node()),
				),
			},
		},
	}, id)
}
