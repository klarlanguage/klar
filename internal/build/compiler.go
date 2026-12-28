package build

import (
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/klarlanguage/klar/internal/analysis"
	"github.com/klarlanguage/klar/internal/ast"
	"github.com/klarlanguage/klar/internal/cli/ansi"
	"github.com/klarlanguage/klar/internal/config/glaslock"
	"github.com/klarlanguage/klar/internal/config/glaspack"
	"github.com/klarlanguage/klar/internal/config/klarbuild"
	"github.com/klarlanguage/klar/internal/klarerrs"
	"github.com/klarlanguage/klar/internal/logger"
	"github.com/klarlanguage/klar/internal/module"
	"github.com/klarlanguage/klar/internal/module/imports"
	"github.com/klarlanguage/klar/internal/parser"
	"github.com/klarlanguage/klar/internal/target"
	"github.com/klarlanguage/klar/internal/util"
	"github.com/klarlanguage/klar/pkg/klarerrors/reporter"
)

type Compiler struct {
	Mode      BuildMode
	Reporter  *reporter.Reporter
	StartTime time.Time
	Errors    []*klarerrs.Error
	Warnings  []*klarerrs.Error
	Progress  Progress
	Parser    Parser
	FS        CompilerFS
	WorkDir   string
	*slog.Logger
	// The klar.build config used for all modules. Can be nil
	ForcedKlarBuild *klarbuild.File
	// The overrides made to klar.build configurations. New values will be
	// taken from [Compiler.ForcedKlarBuild].
	KlarBuildOverrides klarbuild.Overrides

	collectMu sync.Mutex // For the error/warning slice
}

func NewCompiler(mode BuildMode, cwd string) *Compiler {
	return &Compiler{
		Mode:     mode,
		FS:       SystemFS,
		WorkDir:  cwd,
		Reporter: DefaultReporter(),
		Logger:   slog.New(slog.DiscardHandler),
		Progress: HiddenProgress{},
	}
}

func DefaultReporter() *reporter.Reporter {
	return &reporter.Reporter{
		MaxLines:     3,
		Output:       os.Stderr,
		ColorPalette: reporter.DefaultColorPalette(),
		CharacterSet: reporter.DefaultCharacterSet(),
		UseColor:     !ansi.DisableColor,
	}
}

var DefaultStdParserOptions = &parser.Options{MaxErrors: MaxErrors + 1}

func (ld *Compiler) UseStdParser() {
	ld.Parser = NewStdParser(ld.FS, ld.WorkDir, DefaultStdParserOptions)
}

func (ld *Compiler) ProgressHidden() bool {
	_, ok := ld.Progress.(HiddenProgress)
	return ok
}

type BuildMode int

const (
	ModeBuild   BuildMode = iota // Full compilation
	ModeRun                      // Build to cache only
	ModeAnalyze                  // Typed AST only: test, typecheck, LSP
	ModeParse                    // Untyped + resolved AST: format
	ModeTest                     // Resolve test files
)

func (mode BuildMode) ShouldTypecheck() bool { return mode != ModeParse }
func (mode BuildMode) ShouldOptimize() bool  { return mode == ModeBuild }
func (mode BuildMode) ShouldCodegen() bool {
	return mode != ModeParse && mode != ModeAnalyze
}

type Input struct {
	Path     string
	Kind     InputKind
	Manifest *glaspack.Manifest
	PkgInfo  *module.PackageInfo
	Lockfile *glaslock.Lockfile
	// Only if the input came from a klar.build config, or the input is a
	// subpackage and the project root has a config.
	KlarBuild *KlarBuildConfig
	Targets   []target.Target
}

func (i *Input) IsSingleFile() bool {
	return i.Kind == KindFile || i.Kind == KindStdin
}

// TODO: Refactor this to optimize struct size

type Module struct {
	Path        string                  // Directory path, or file if single-file
	Programs    map[string]*ast.Program // Keys are file basenames (with extensions)
	ModTimes    map[string]time.Time    // Same basenames as Programs
	Checked     *analysis.Module        // Typechecked module
	SingleFile  bool
	Stdin       bool
	Failed      bool     // Has errors
	sortedFiles []string // Don't access directly; use [Module.SortedFiles]()
	KlarBuild   *KlarBuildConfig
}

func (m *Module) SortedFiles() []string {
	if m.sortedFiles == nil {
		m.sortedFiles = slices.Sorted(maps.Keys(m.Programs))
	}
	return m.sortedFiles
}

// Includes the file extension
func (m *Module) FilePath(base string) string {
	if m.SingleFile {
		return m.Path
	}
	return filepath.Join(m.Path, base)
}

// Name returns the module name. If m is a single file, Name returns
// the file name without the extension.
func (m *Module) Name() string {
	if m.Stdin {
		return stdinName
	}
	return strings.TrimSuffix(filepath.Base(m.Path), ".klar")
}

func (m *Module) Deps(yield func(imports.ImportPath) bool) {
	// Sort the file names for reproducible debugging results
	for _, file := range m.SortedFiles() {
		for dep := range m.Programs[file].Deps {
			if !yield(dep) {
				return
			}
		}
	}
}

type Deps map[string]*Module // Keys are stringed import paths

func (d *Deps) Set(m *Module, importPath string) {
	if *d == nil {
		*d = make(Deps)
	}
	(*d)[importPath] = m
}

func (d *Deps) TryGet(importPath string) (*Module, bool) {
	mod, ok := (*d)[importPath]
	return mod, ok
}

func (d *Deps) Get(importPath string) *Module {
	return (*d)[importPath]
}

func (d *Deps) Has(importPath string) bool {
	_, ok := (*d)[importPath]
	return ok
}

func (ld *Compiler) Abs(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(ld.WorkDir, path)
}

func (ld *Compiler) ResetState() {
	ld.ResetErrorsAndWarnings()
}

func (ld *Compiler) ResetErrorsAndWarnings() {
	// Error and warning slices from the previous session may have been passed
	ld.Errors = ld.Errors[len(ld.Errors):]
	ld.Warnings = ld.Warnings[len(ld.Errors):]
}

// Logging
// ==========

// CloseLogger closes the logger if it is a [LogHandler] and the output file needs closing.
func (ld *Compiler) CloseLogger() error {
	if h, ok := ld.Logger.Handler().(*logger.LogHandler); ok {
		return h.Close()
	}
	return nil
}

// SetLogger sets b's Logger and verbosity. If verbose is true, b.Logger is set
// to [os.Stderr]. If the $KLAR_LOG_FILE environment variable is set, regardless
// of the value of verbose, b.Logger is set to write to that file. If the
// $KLAR_DEBUG variable is enabled, b.Logger is set to write to stderr. Otherwise,
// b.Logger is set to nil. SetLogger returns an error if it fails to
// open $KLAR_LOG_FILE.
func SetLogger(b *Compiler, verbose, json bool) error {
	l, err := util.SetLogger(verbose, json)
	if err != nil {
		return err
	}
	b.Logger = l
	/* if b.Logger.Enabled(context.Background(), slog.LevelDebug) {
		b.IsDebug = true
	} */
	return nil
}
