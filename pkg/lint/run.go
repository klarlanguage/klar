package lint

import (
	"github.com/klarlanguage/klar/internal/build"
	"github.com/klarlanguage/klar/internal/config/klarlint"
)

// TODO: Create and use a more common Module type outside of the build package
type Module = build.Module

type Runner struct {
	Diagnostics chan *Diagnostic
	Modules     []*Module
	FS          build.CompilerFS
}

func NewRunner(mods []*Module) *Runner {
	return &Runner{
		Diagnostics: make(chan *Diagnostic),
		Modules:     mods,
		FS:          build.SystemFS,
	}
}

type LinterContext struct {
	*Module
	runner       *Runner
	GetRuleLevel func(Rule) klarlint.DiagnosticLevel
}

func (r *Runner) NewLinterContext(
	mod *Module, getRuleLevel func(Rule) klarlint.DiagnosticLevel,
) *LinterContext {
	return &LinterContext{runner: r, GetRuleLevel: getRuleLevel, Module: mod}
}

func (lc *LinterContext) RuleEnabled(r Rule) bool {
	return lc.GetRuleLevel(r) != klarlint.SuppressLevel
}

func (lc *LinterContext) Report(d *Diagnostic) {
	lc.runner.Diagnostics <- d
}

func (lc *LinterContext) Reset() {
	lc.runner = nil
	lc.GetRuleLevel = nil
	lc.Module = nil
}

func (lc *LinterContext) FS() build.CompilerFS { return lc.runner.FS }

func (lc *LinterContext) LookupModule(path string) *Module {
	for _, mod := range lc.runner.Modules {
		if mod.Path == path {
			return mod
		}
	}
	return nil
}
