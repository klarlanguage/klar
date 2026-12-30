package build

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/config"
	"github.com/klarlanguage/klar/internal/config/glaspack"
	"github.com/klarlanguage/klar/internal/module"
	"github.com/klarlanguage/klar/internal/module/imports"
)

const sep = string(filepath.Separator)

// ResolveInput returns an [Input] for file path s, and any error that occurred
// while resolving files on the compiler's filesystem.
//
// s may also be in one of the following formats:
//
//	@import.path  Resolve a module from the current project
//	-	          An input read from standard input
func (c *Compiler) ResolveInput(s string) (i *Input, err error) {
	switch {
	case s == "-":
		// Input is a file from stdin. Don't use a manifest
		return &Input{Kind: KindStdin}, nil
	case s[0] == '@':
		return c.resolveModuleInput(s[1:])
	}
	s = c.Abs(s)
	info, err := c.FS.Stat(s)
	switch {
	case err != nil:
		return nil, &FilesystemError{"stat", s, err}
	case info.IsDir():
		// Ensure the user isn't passing the 'test' folder as an input outside of test mode
		if c.Mode != ModeTest && info.Name() == module.TestDir {
			return nil, &InterfaceError{Code: ErrTestInput, Value: s}
		}
		// Directory: module or package
		i = &Input{Path: s, Kind: KindModule}
		if module.IsPackage(s) {
			i.Kind = KindPackage
		}
	default:
		// File
		if !module.IsKlarFile(s) {
			return nil, &InterfaceError{Code: ErrNotAKlarFile, Value: s}
		}
		i = &Input{Path: s, Kind: KindFile}
	}
	// Resolve the manifest and get the PackageInfo
	if err := c.ResolveInputManifest(i); err != nil {
		return nil, err
	}
	// Set the input's target
	if i.Manifest != nil {
		i.Targets = i.Manifest.Target
	}
	return i, nil
}

// ResolveInputSubpackages returns the subpackages in inp. It assumes
// that inp.Kind == [KindPackage]. If inp doesn't have subpackages, only
// inp is returned, with no error.
func (c *Compiler) ResolveInputSubpackages(inp *Input) ([]*Input, error) {
	pkgDir := filepath.Join(inp.Path, module.PkgDir)
	pkgs, err := c.FS.ReadDir(pkgDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// Not a monorepo; return the input itself
			return []*Input{inp}, nil
		}
		return nil, &FilesystemError{"read", pkgDir, err}
	}

	// Ensure this package isn't already in a 'pkg' folder. That would
	// mean the input has '.../pkg/x/pkg' and is an invalid project.
	prevPkgDir, _ := filepath.Split(inp.Path)
	if filepath.Base(prevPkgDir) == module.PkgDir {
		return nil, &InterfaceError{Value: pkgDir, Code: ErrNestedKlarFolder}
	}

	inps := make([]*Input, len(pkgs))
	for i, pkg := range pkgs {
		pkgPath := pkgDir + sep + pkg.Name()
		if !pkg.IsDir() {
			return nil, &InterfaceError{Code: ErrFileInPkgDir, Value: pkgPath}
		}
		inps[i] = &Input{Kind: KindModule, Path: pkgPath}
		c.Info(
			"Found subpackage",
			slog.String("input", inp.Path), slog.String("subpkg", pkgPath),
		)
	}
	return inps, nil
}

// TODO
func (c *Compiler) resolveModuleInput(path string) (*Input, error) {
	if path == "" { // '@'
		return nil, &InterfaceError{Code: ErrModuleDescriptor}
	}
	importPath := imports.NewImportPath(path)
	// If the input refers to a module import path (`@...`), use the manifest
	// for the cwd. If the import path is stdlib, no manifest is needed
	// (except for defining the target)
	if importPath.IsStdlib() {
	}
	panic("module import paths are not supported yet")
}

// May not find a manifest (i.Manifest will be nil)
func (c *Compiler) ResolveInputManifest(i *Input) error {
	dir := i.Path
	if i.Kind == KindFile {
		dir = filepath.Dir(dir)
	}
	pi, err := c.ResolvePackage(dir)
	switch {
	case err != nil:
		return err
	case pi != nil:
	case i.Kind == KindFile:
		// Single-file inputs don't have to have a manifest
		return nil
	case i.Kind == KindPackage, i.Kind == KindModule:
		return &InterfaceError{Code: ErrNoManifest, Value: dir}
	}
	i.Manifest = pi.Manifest
	i.PkgInfo = pi
	return nil
}

// Deprecated: The compiler is moving to module-specific klar.build configurations.
func (i *Input) ResolveKlarBuild(c *Compiler) (path string) {
	dir := i.Path
	if i.Kind == KindFile {
		dir = filepath.Dir(i.Path)
	}
	checkDir := func(dir string) bool {
		klarBuild := dir + sep + module.BuildFile
		if _, err := c.FS.Stat(klarBuild); err == nil {
			path = klarBuild
			return true
		}
		return false
	}
	// Look inside directory before outside
	if checkDir(dir) {
		return
	}
	_, projRoot := module.PackageRoot(dir)
	if dir == projRoot || checkDir(projRoot) { // Check project root
		return
	} else if i.Kind == KindFile {
		return // For projectless input: don't look outside
	}
	for {
		// Stop after project directory (i.Path may be a project directory)
		if _, ok := module.KlarPackageDirs[filepath.Base(dir)]; ok {
			return
		}
		parent := filepath.Dir(dir)
		if dir == parent {
			return // At root
		}
		dir = parent
		if checkDir(dir) || dir == projRoot /* Stop at project root */ {
			return
		}
	}
}

/* if configPath := i.ResolveKlarBuild(c); configPath != "" {
	var warn []*klon.Error
	if i.KlarBuild, warn, err = klarbuild.Parse(configPath); err != nil {
		return nil, err
	}
	c.PrintKlonWarnings(warn, configPath)
	break
} */

// A map of file paths to manifests to their parsed manifests.
var manifestCache map[string]*glaspack.Manifest

// ResolvePackage resolves the manifest for dir and parses it.
// Any manifest from dir's package and project directory will be merged,
// and those directories will also be returned. If there are no manifests,
// ResolvePackage returns (nil, nil).
func (c *Compiler) ResolvePackage(dir string) (*module.PackageInfo, error) {
	if manifestCache == nil {
		manifestCache = make(map[string]*glaspack.Manifest)
	}

	var (
		pkgDir, projDir = module.PackageRoot(dir)
		pkgMan, projMan *glaspack.Manifest
	)
	for i, loc := range [...]struct {
		dir string
		man **glaspack.Manifest
	}{
		{pkgDir, &pkgMan}, {projDir, &projMan},
	} {
		if i == 1 && pkgDir == projDir {
			break // Project and package directory are the same
		}
		manPath := loc.dir + sep + module.ManifestFile
		if m, ok := manifestCache[manPath]; ok {
			*loc.man = m
			continue
		}
		m, warn, err := glaspack.Parse(manPath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue // If the manifest doesn't exist, leave it nil
			}
			return nil, &InterfaceError{
				Code:  ErrInvalidConfig,
				Err:   err,
				Value: manPath,
			}
		}
		manifestCache[manPath] = m
		*loc.man = m
		c.PrintKlonWarnings(warn, manPath)
	}

	if pkgMan == nil && projMan == nil {
		return nil, nil
	}
	m, err := glaspack.Merge(pkgMan, projMan)
	return module.NewPackageInfo(pkgDir, projDir, m), err
}

// ResolveInputModules returns empty [Module] for each module in ld's Input.
// Subpackages should have already been resolved as separate inputs before
// loading.
func (ld *Loader) ResolveInputModules() (modules []*Module, klarFiles int, err error) {
	switch ld.Kind {
	case KindPackage:
		ld.Info("Resolving package", slog.String("path", ld.Path))
		modules, klarFiles, err = ld.loadPackageModules(ld.Path, true)
	case KindFile:
		name := filepath.Base(ld.Path)
		if ld.Mode != ModeTest && module.IsTestFile(name) {
			return nil, 0, &InterfaceError{Code: ErrTestInput, Value: ld.Path}
		}
		ld.Info("Resolved file", slog.String("path", ld.Path))
		return []*Module{{
			Path:       ld.Path,
			Programs:   map[string]*ast.Program{name: nil},
			SingleFile: true,
			KlarBuild:  ld.Input.KlarBuild,
		}}, 1, nil
	case KindStdin:
		ld.Info("Resolved file from stdin")
		return []*Module{{
			Path:       stdinName,
			Programs:   map[string]*ast.Program{stdinName: nil},
			SingleFile: true,
			Stdin:      true,
			KlarBuild:  ld.Input.KlarBuild,
		}}, 1, nil
	case KindModule:
		ld.Info("Resolving input module", slog.String("modulePath", ld.Path))
		klarFiles, err = ld.loadModulesInDir(ld.Path, &modules, 0, ld.Input.KlarBuild)
	}
	if klarFiles == 0 && ld.Root && err == nil {
		// This error isn't shown when compiling imported dependencies. If a
		// dependency provides no Klar files or exports, an error will be
		// raised during typechecking/importing.
		err = &InterfaceError{Code: ErrNoKlarFiles, Value: ld.Path}
	}
	return
}

// loadModulesInDir reads the contents of dir, appending the resolved child modules
// and nested modules into modules. loadModulesInDir reports an error if it encounters
// a submodule when depth is [MaxModuleDepth], per the Klar Project Structure spec.
//
// parentKlarBuild is used as the resolved modules' [Module.KlarBuild]
// configurations if they don't have their own; it may be nil.
func (ld *Loader) loadModulesInDir(
	dir string, modules *[]*Module, depth int, parentKlarBuild *KlarBuildConfig,
) (klarFiles int, err error) {
	items, err := ld.FS.ReadDir(dir)
	if err != nil {
		return klarFiles, &FilesystemError{"read", dir, err}
	}
	m := &Module{
		Path:      dir,
		Programs:  make(map[string]*ast.Program, len(items)),
		KlarBuild: parentKlarBuild,
	}
	// Parse any module-level klar.build configuration
	_, kb, err := config.ResolveAndMerge(
		&parentKlarBuild, module.BuildFile, dir, ld.parseKlarBuild,
	)
	if err != nil {
		// TODO: The error from ResolveAndMerge should be wrapped. Also
		// do it for all other calls of it.
		return klarFiles, err
	}
	if kb != nil {
		m.KlarBuild = kb
	}
	*modules = append(*modules, m)

	for _, d := range items {
		name := d.Name()
		path := dir + sep + name
		switch {
		case d.IsDir(): // Submodule
			if depth >= module.MaxModuleDepth {
				err = &InterfaceError{Value: path, Code: ErrMaxModuleDepth}
				return
			}
			ld.Info("Resolving submodule", slog.String("modulePath", path))
			n, err := ld.loadModulesInDir(path, modules, depth+1, parentKlarBuild)
			klarFiles += n
			if err != nil {
				return klarFiles, err
			}
		case module.IsTestFile(name):
			if filepath.Base(dir) != module.TestDir {
				// Test files must be in test/ folders
				// TODO: Should this remain a requirement?
				err = &InterfaceError{Value: path, Code: ErrMisplacedTest}
				return
			}
			fallthrough
		case module.IsKlarFile(name):
			m.Programs[name] = nil
			klarFiles++
		}
	}
	return
}

// TODO: Remove nesting parameter. It is always true.
func (ld *Loader) loadPackageModules(path string, nesting bool) (
	modules []*Module, klarFiles int, err error,
) {
	defer func() {
		if err != nil {
			ld.Error(
				"Error while resolving package",
				slog.String("package", path), slog.Any("error", err),
			)
		}
	}()
	items, err := ld.FS.ReadDir(path)
	if err != nil {
		return nil, klarFiles, &FilesystemError{"read", path, err}
	}
	for _, d := range items {
		name := d.Name()
		fullPath := path + sep + name
		if !d.IsDir() {
			// Report an error if there's a Klar file directly in a package
			// Extensionless files are still allowed
			if strings.HasSuffix(name, ".klar") {
				err = &InterfaceError{Value: fullPath, Code: ErrFileInRoot}
				return
			}
			continue
		}
		switch name {
		case module.PkgDir: // pkg
			if nesting {
				err = &InterfaceError{Value: fullPath, Code: ErrNestedKlarFolder}
				return
			}
			panic(fmt.Sprintf(
				"subpackages should have been resolved before compilation: found %s",
				fullPath,
			))
		case module.LocalDataDir: // .klar
			if nesting {
				err = &InterfaceError{Value: fullPath, Code: ErrNestedKlarFolder}
				return
			}
		case module.SharedDir: // shared
			if nesting {
				err = &InterfaceError{Value: fullPath, Code: ErrNestedKlarFolder}
				return
			}
			fallthrough
		case module.CmdDir, module.TestDir: // cmd, test
			if name == module.TestDir && ld.Mode != ModeTest {
				break // Load test folder only in test mode
			}
			// The only Klar project directories that contain buildable modules,
			// inclding shared/, other than src/
			ld.Debug("Resolving modules in", slog.String("path", fullPath))
			// TODO: Resolve a klar.build config for the package
			n, err := ld.loadModulesInDir(fullPath, &modules, 0, nil)
			klarFiles += n
			if err != nil {
				return modules, klarFiles, err
			}
		case module.SrcDir: // src
			n, err := ld.loadSrcModules(fullPath, &modules, nil)
			klarFiles += n
			if err != nil {
				return modules, klarFiles, err
			}
		default:
			// Other directory: ignore
			ld.Info("Ignoring top-level directory", slog.String("dir", fullPath))
			continue
		}
	}
	return modules, klarFiles, nil
}

func (ld *Loader) loadSrcModules(
	dir string, modules *[]*Module, parentKlarBuild *KlarBuildConfig,
) (klarFiles int, err error) {
	items, err := ld.FS.ReadDir(dir)
	if err != nil {
		return klarFiles, &FilesystemError{"read", dir, err}
	}
	// A klar.build config can be directly inside the src/ folder
	if _, _, err = config.ResolveAndMerge(
		&parentKlarBuild, module.BuildFile, dir, ld.parseKlarBuild,
	); err != nil {
		return klarFiles, err
	}
	for _, d := range items {
		name := d.Name()
		path := dir + sep + name
		switch {
		case d.IsDir(): // Module
			ld.Debug("Resolving module", slog.String("modulePath", path))
			n, err := ld.loadModulesInDir(path, modules, 0, parentKlarBuild)
			klarFiles += n
			if err != nil {
				return klarFiles, err
			}
		case module.IsTestFile(name):
			err = &InterfaceError{Value: path, Code: ErrMisplacedTest}
			return
		case module.IsKlarFile(name):
			err = &InterfaceError{Value: path, Code: ErrFileInRoot}
			return
		}
	}
	return
}
