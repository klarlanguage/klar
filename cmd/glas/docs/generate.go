package docs

import (
	"fmt"
	"os"

	buildcmd "github.com/klarlanguage/klar/cmd/klar/build"
	"github.com/klarlanguage/klar/internal/analysis"
	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/build"
	"github.com/klarlanguage/klar/internal/cli"
	"github.com/klarlanguage/klar/internal/config/glaspack"
	"github.com/klarlanguage/klar/internal/klardoc"
)

// GenerateProject generates klardoc.json documentation for the given project.
// The project will be compiled.
func GenerateProject(projPath string, genFlags klardoc.GenerateFlags) (*klardoc.File, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current working directory: %w", err)
	}
	// TODO: GenerateProject may be called by the LSP. Don't exit on error.
	// RunBuild may also have to be modified to return an error instead of exiting
	// (only happens with bad inputs).
	pc := build.NewProjectCompiler(build.NewCompiler(build.ModeAnalyze, cwd))
	res, err := buildcmd.RunBuild(pc, []string{projPath}, nil)
	switch {
	case err != nil:
		return nil, err
	case len(res.Errors) > 0:
		buildcmd.ShowResult(res, pc.Compiler)
		cli.Exit(1)
	case len(res.Warnings) > 0:
		buildcmd.ShowResult(res, pc.Compiler)
	case len(pc.Inputs) == 1 && pc.Inputs[0].Kind != build.KindPackage:
		// [*klardoc.File] can only be generated for packages
		return nil, fmt.Errorf("projPath %q is not a package or project", projPath)
	}
	// TODO: 'shared' modules may have not been compiled (only compiled if
	// imported). Check to see if they have been compiled, otherwise compile
	// them as an input, if the 'shared' folder exists.
	var (
		files = make(map[string]*ast.Program)
		// The compiler creates 1 input per subpackage
		pkgs     = make([]klardoc.PackageToGenerate, len(pc.Inputs))
		inputMap = make(map[*build.Input]*klardoc.PackageToGenerate, len(pc.Inputs))
	)
	for i, inp := range pc.Inputs {
		pkgs[i] = klardoc.PackageToGenerate{PackageInfo: inp.PkgInfo}
		inputMap[inp] = &pkgs[i]
	}
	for inp, deps := range res.AllModules {
		// Inputs only
		if _, ok := inputMap[inp]; !ok {
			continue
		}
		pkg := inputMap[inp]
		pkg.Modules = make([]*analysis.Module, len(*deps))
		var i int
		for _, mod := range *deps {
			// Add ASTs
			for name, prog := range mod.Programs {
				files[mod.FilePath(name)] = prog
			}
			// Add the module to the package
			pkg.Modules[i] = mod.Checked
			i++
		}
	}
	var projManifest *glaspack.Manifest
	var sharedMods []*analysis.Module
	f := klardoc.GenerateProject(projPath, projManifest, pkgs, sharedMods, files, genFlags)
	return f, nil
}
