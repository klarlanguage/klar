package docs

import (
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"

	"github.com/klarlanguage/klar/internal/cli"
	"github.com/klarlanguage/klar/internal/cli/ansi"
	"github.com/klarlanguage/klar/internal/klardoc"
	"github.com/klarlanguage/klar/internal/module"
	"github.com/klarlanguage/klar/pkg/argparse"
)

func Run(p *argparse.Parser) {
	var (
		showWebDocs = p.Flag("web").Bool()
		jsonDocs    = p.Flag("json").Bool()
		generate    = p.Flag("generate").Bool()
		modPath     = p.ArgByName("module")
	)
	// Check for incompatible flag combinations
	if p.Flag("web").Bool() {
		for _, flag := range [...]string{"generate", "json", "names"} {
			if p.Flag(flag).Set {
				cli.ColorErrorfln(
					"The <c!>--%s</c!> flag can't be set when displaying the web documentation",
					flag,
				)
				cli.Exit(2)
			}
		}
	}

	// Generate project documentation before doing anything else. For the
	// --search or --names flags, project documentation isn't needed; only
	// the passed module needs to be compiled
	var (
		projPath string
		f        *klardoc.File
		err      error
	)
	needProjDocs := generate || jsonDocs ||
		(!p.Flag("search").Set && !p.Flag("names").Bool())
	if needProjDocs {
		f, projPath, err = generateProjectDocs(modPath, p.Flag("private").Bool())
		if err != nil {
			cli.Failure("Failed to generate project docs:", err)
		}
	}

	if generate {
		klardocPath, err := writeKlarDocJSON(f, projPath)
		if err != nil {
			cli.FailureDetailf("Failed to write %q: ", err.Error(), klardocPath)
		}
		ansi.TagPrintfln("<g!>Wrote project docs to <c>%s</c>!</>", klardocPath)
	}
	if jsonDocs {
		if err = json.MarshalWrite(os.Stdout, f, jsonFlags...); err != nil {
			cli.Failure("Failed to generate docs:", err)
		}
	}

	if showWebDocs {
		startServer()
	}
}

func generateProjectDocs(modPath string, includePrivateObjs bool) (
	f *klardoc.File, projPath string, err error,
) {
	if modPath == "" {
		if modPath, err = os.Getwd(); err != nil {
			return nil, "", fmt.Errorf("couldn't get current directory: %w", err)
		}
	}
	_, projPath = module.PackageRoot(modPath)
	var genFlags klardoc.GenerateFlags
	if includePrivateObjs {
		genFlags |= klardoc.IncludePrivateDecls
	}
	f, err = GenerateProject(projPath, klardoc.KlarDocJSONFlags|genFlags)
	return
}

var jsonFlags = []json.Options{json.Deterministic(true)}

func writeKlarDocJSON(f *klardoc.File, projPath string) (klardocPath string, err error) {
	klardocPath = filepath.Join(projPath, module.DocsFile)
	file, err := os.Create(klardocPath)
	if err != nil {
		return klardocPath, err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	return klardocPath, json.MarshalWrite(file, f, jsonFlags...)
}

var Flags = argparse.NewParser("[module]").
	BoolFlag("web", "Show documentation in your browser", false, "w").
	BoolFlag("generate", "Generate 'klardoc.json' documentation to the project root", false, "g").
	StringFlag("search", "Search for an export within the module. Globs are supported", "query", "", "q").
	BoolFlag("json", "Write 'klardoc.json'-format JSON to standard output", false).
	BoolFlag("names", "Display only the names of exported objects in the module", false).
	BoolFlag("private", "Include documentation for private/unexported objects", false)

var LongDescription = `Shows documentation for a given module or package. The 'module' argument can be a Klar-style import path, a reference to an object within a module (or the current module), a filesystem path to a module or package, or the name of an installed package. If none is provided, the closest module or package will be used. The documentation contains all of the exported objects in the module, with descriptions generated from comments in the source code.

By default, the documentation is displayed in the terminal. To display a navigatable version of the documentation in your browser, use the '--web' flag. The served documentation is similar to the ` + ansi.Hyperlink("Klar package documentation website", "https://klarlanguage.github.dev/packages") + `. A local server will be started to serve the documentation.

The '--generate' flag can be used to generate a 'klardoc.json' file in the project root, which can be used by external tools to display documentation, and by the Klar package documentation website for users to view documentation for your packages without installing them. It is recommended to generate this file before publishing a new version of your package. The '--generate' flag generates documentation for all packages and modules in the project, therefore the '[module]' argument must not be provided.

If you want the same documentation format, but don't want to write it to disk (or you want to write it to a different path), use the '--json' flag instead. Unlike '--generate', '--json' can generate documentation for a specific module.`
