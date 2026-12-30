package klardoc

import (
	"github.com/klarlanguage/klar/internal/analysis"
	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/config/glaspack"
	"github.com/klarlanguage/klar/internal/module"
)

type GenerateFlags uint8

const (
	// Always use forward slashes in file paths, including on Windows. Should be
	// enabled when generating klardoc.json files.
	UseForwardSlashes   GenerateFlags = 1 << iota
	IncludePrivateDecls               // Include private declarations in documentation
)

type PackageToGenerate struct {
	*module.PackageInfo
	Modules []*analysis.Module
}

func GeneratePackage(p PackageToGenerate, files map[string]*ast.Program, flags GenerateFlags) *Package {
	pkg := &Package{
		Name:        p.Manifest.Name,
		Description: p.Manifest.Description,
		Version:     p.Manifest.Version,
		Modules:     make([]*Module, len(p.Modules)),
	}
	for i, mod := range p.Modules {
		pkg.Modules[i] = GenerateModule(mod, p.Dir, files, flags)
	}
	return pkg
}

// files is a map of all file paths. projManifest may be nil.
func GenerateProject(
	projRoot string, projManifest *glaspack.Manifest,
	pkgs []PackageToGenerate, shared []*analysis.Module,
	files map[string]*ast.Program, flags GenerateFlags,
) *File {
	f := &File{}

	// Project info, if present
	if projManifest != nil {
		f.Name = projManifest.Name
		f.Description = projManifest.Description
		if !projManifest.Version.IsZero() {
			f.Version = &projManifest.Version
		}
	}

	// Packages
	for i, p := range pkgs {
		pkg := GeneratePackage(p, files, flags)
		if isRootPkg := len(pkgs) == 1 && p.Dir == p.ProjectDir; isRootPkg {
			f.Package = pkg
		} else {
			if f.Packages == nil {
				f.Packages = make([]*Package, len(pkgs))
			}
			f.Packages[i] = pkg
		}
	}

	// Shared modules
	if len(shared) > 0 {
		f.Shared = make([]*Module, len(shared))
		for i, mod := range shared {
			f.Shared[i] = GenerateModule(mod, projRoot, files, flags)
		}
	}

	return f
}
