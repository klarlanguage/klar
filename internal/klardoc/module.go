package klardoc

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/klarlanguage/klar/internal/analysis"
	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/target"
)

type moduleGenerator struct {
	// Index of last read comment in each file's [ast.Program.Comments]
	currCommentPos []int
	files          map[string]*ast.Program
	flags          GenerateFlags
}

func GenerateModule(
	mod *analysis.Module, pkgRoot string,
	files map[string]*ast.Program, flags GenerateFlags,
) *Module {
	srcPath, err := filepath.Rel(pkgRoot, mod.Path)
	if err != nil {
		panic(fmt.Sprintf("cannot make module path %q relative to package root %q",
			mod.Path, pkgRoot,
		))
	}
	if flags&UseForwardSlashes != 0 && filepath.Separator == '\\' {
		srcPath = strings.ReplaceAll(srcPath, string(filepath.Separator), "/")
	}
	fileMap := mod.FileNameMap()
	docMod := &Module{
		SourcePath: srcPath,
		Doc:        "",
		Files:      make([]string, len(fileMap)),
		// Some declarations in the module are private
		Declarations: make([]*Declaration, 0, len(mod.Context.Declarations)),
	}
	for _, fid := range slices.Sorted(maps.Keys(fileMap)) {
		docMod.Files[fid-1] = fileMap[fid] // [analysis.FileID] is 1-based
	}

	mg := &moduleGenerator{
		currCommentPos: make([]int, len(fileMap)),
		files:          files,
		flags:          flags,
	}
	for _, obj := range mod.Context.SortedDecls() {
		if !obj.Public && flags&IncludePrivateDecls == 0 {
			continue
		}
		kind, declData := mg.generateDeclarationData(obj)
		decl := &Declaration{
			Name:            obj.Name,
			Location:        objectLocation(obj),
			Public:          obj.Public,
			Kind:            kind,
			DeclarationData: declData,
			Doc:             "",
			Attributes:      convertObjectAttributes(obj),
		}
		docMod.Declarations = append(docMod.Declarations, decl)
	}
	return docMod
}

func objectLocation(o *analysis.Object) Location {
	return Location{
		File:     uint(o.File) - 1,
		Position: [2]uint32{o.Range.Start.Line, o.Range.End.Col},
	}
}

func convertObjectAttributes(o *analysis.Object) *Attributes {
	if o.Attrs == nil {
		return nil
	}
	a := &Attributes{
		Deprecated: (*Deprecation)(o.Attrs.Deprecated),
		Target:     o.Attrs.Target,
		Added:      o.Attrs.Added,
		Name:       o.Attrs.Name,
	}
	if len(o.Attrs.External) > 0 {
		a.External = &ExternalAttribute{
			Targets: make([]target.Target, 0, len(o.Attrs.External)),
		}
		// TODO: Implement once [analysis.External] is implemented
		/* for _, ext := range o.Attrs.External {
			a.External.Targets = append(a.External.Targets)
		} */
	}
	return a
}

func (mg *moduleGenerator) generateDeclarationData(o *analysis.Object) (DeclarationKind, DeclarationData) {
	return 0, nil
}
