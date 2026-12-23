package lsp

import (
	"fmt"
	"log/slog"

	"github.com/klarlanguage/klar/internal/lsp/klar"
	"github.com/klarlanguage/klar/internal/lsp/klon"
	"github.com/klarlanguage/klar/internal/ranges"
	"github.com/klarlanguage/klar/pkg/lsp"
	"github.com/klarlanguage/klar/pkg/lsp/rpc"
)

func (s *Server) didOpen(params lsp.DidOpenTextDocumentParams) {
	td := params.TextDocument
	path := StripScheme(td.Uri)
	s.fs.WriteFile(path, []byte(td.Text))
	// Set the language to either Klar or Klon
	f := s.fs.Files[path]
	f.SetLanguage(td.LanguageId)

	// Compile
	if f.IsKlar() {
		s.loadPackageFor(path)
		// The module may have been typechecked as a dependency, so don't
		// recompile unless it has changed (didChange)
		if kf := f.Klar; kf.Module == nil || kf.Module.Module == nil {
			s.compileKlarModule(kf.ModulePath)
		}
	} else {
		s.compileKlonFile(path)
	}
	s.Debug(
		"Opened file",
		slog.String("uri", string(td.Uri)),
		slog.String("language", string(td.LanguageId)),
	)
}

func (s *Server) didChange(params lsp.DidChangeTextDocumentParams) {
	path := StripScheme(params.TextDocument.Uri)
	for _, change := range params.ContentChanges {
		// In our capabilities (see [Server.getCapabilities]), we said we
		// support full document changes
		//
		// TODO: The value of the change union will be the partial change, only due
		// to a bug with [rpc.Union]. Only Text (not Range) will be populated.
		var text string
		if change.Curr() == 0 {
			partial := change.A()
			// Note that the range 0:0-0:0 isn't considered zero, and can refer to the
			// first character in the file
			if partial.Range != (lsp.Range{lsp.Position{0, 0}, lsp.Position{0, 0}}) {
				if s.logEnabled() {
					s.Error(fmt.Sprintf(
						"textDocument/didChange: change must not be partial: got range %+v",
						partial.Range,
					))
				}
				return
			}
			text = change.A().Text
		} else { // Full change
			text = change.B().Text
		}
		s.fs.WriteFile(path, []byte(text))
	}

	// Recheck the file
	if file := s.fs.Files[path]; file.IsKlar() {
		// s.loadPackageFor(path)
		s.compileKlarModule(file.Klar.ModulePath)
	} else {
		// TODO: Handle Klon changes
		s.compileKlonFile(path)
	}
	// It would be terrible to log each change
}

func (s *Server) hover(id rpc.ID, params lsp.HoverParams) {
	filePath := StripScheme(params.TextDocument.Uri)
	f := s.fs.Files[filePath]
	if f.PosMapper == nil {
		f.makePositionMap()
	}
	pos := s.toASTPosition(params.Position, filePath)

	var (
		content string
		rang    ranges.Range
		err     error
	)
	if f.IsKlar() {
		content, rang, err = klar.Hover(pos, f.Klar)
	} else {
		content, rang, err = klon.Hover(pos, f.Klon.AST)
	}

	// Response: [lsp.Hover] | null
	switch {
	case err != nil:
		s.sendError(err.Error(), id, rpc.InternalError)
	case content == "":
		s.sendResponse(nil, id)
	default:
		s.sendResponse(lsp.Hover{
			Range: new(s.toLSPRange(rang, filePath)),
			Contents: rpc.Union3[lsp.MarkupContent, lsp.MarkedString, []lsp.MarkedString]{
				lsp.MarkupContent{Kind: lsp.MarkupMarkdown, Value: content},
			},
		}, id)
	}
}

func (s *Server) documentColor(id rpc.ID, td lsp.TextDocumentIdentifier) {
	file, ok := s.fs.Files[StripScheme(td.Uri)]
	if !ok {
		s.Error(
			"File not found while responding to documentColor request",
			slog.String("uri", string(td.Uri)),
		)
		return
	}
	var colors []lsp.Color
	if false && file.IsKlar() {
		colors = klar.GetColors(file.Klar.AST)
	} else if !file.IsKlar() {
		colors = klon.GetColors(file.Klon.AST)
	}
	s.sendResponse(colors, id)
}
