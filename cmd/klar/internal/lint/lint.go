package lint

import (
	"cmp"
	"fmt"
	"iter"
	"maps"
	"strings"
	"sync"

	buildcmd "github.com/klarlanguage/klar/cmd/klar/internal/build"
	"github.com/klarlanguage/klar/internal/build"
	"github.com/klarlanguage/klar/internal/cli"
	"github.com/klarlanguage/klar/internal/config/klarlint"
	"github.com/klarlanguage/klar/internal/klarerrs"
	"github.com/klarlanguage/klar/pkg/argparse"
	"github.com/klarlanguage/klar/pkg/klon"
	"github.com/klarlanguage/klar/pkg/lint"
	"github.com/klarlanguage/klar/pkg/lint/suite"
)

func Run(p *argparse.Parser) {
	if ok, f1, f2 := p.CheckFlagConflicts([][2]string{
		{"json", "diff"},
		{"json", "compact"},
		{"json", "quiet"},
		{"quiet", "diff"},
		{"quiet", "compact"},
		{"quiet", "verbose"},
	}); !ok {
		cli.Failuref("'--%s' and '--%s' can't be used together", f1, f2)
	}
	if p.Flag("list").Bool() {
		listLintersAndRules()
		cli.Exit(0)
	}

	cwd, err := build.Cwd()
	if err != nil {
		cli.FailureError(err)
	}
	c := build.NewCompiler(build.ModeAnalyze, cwd)
	pc := build.NewProjectCompiler(c)
	// TODO: Logging
	res, err := buildcmd.RunBuild(pc, p.VarArgByName("inputs"), &buildcmd.CLIFlags{
		Parser:         p,
		ConfigFlagName: "", // TODO: No --klarbuild flag yet
	})
	switch {
	case false && p.Flag("json").Bool():
		// TODO: Output build failure as JSON
	case err != nil:
		buildcmd.HandleCriticalBuildError(err, c)
	case len(res.Errors) > 0:
		buildcmd.ShowResult(res, c)
		cli.Exit(1)
	}

	diagCh, errCh := LintModules(res.Modules)
	showResults(res.Warnings, diagCh, errCh)
}

type modulePatherError interface {
	error
	ModulePath() string
}

type lintError struct {
	modPath string
	error
}

func (le lintError) ModulePath() string { return le.modPath }

func LintModules(mods []*build.Module) (chan *lint.Diagnostic, chan modulePatherError) {
	var (
		modConfigs             = getModuleConfigs(mods)
		linterNames, ruleNames = getLinters(modConfigs)
		r                      = lint.NewRunner(mods)
		errCh                  = make(chan modulePatherError)
		wg                     sync.WaitGroup
	)
	for _, mod := range mods {
		// TODO: There will be a lot of repeated work when a configuration
		// is for multiple modules. Config errors will also be duplicated.
		var linters iter.Seq2[*lint.Linter, klarlint.RuleSetting]
		var ruleOpts map[lint.Rule]klarlint.RuleSetting

		if conf := modConfigs[mod]; conf != nil {
			linterMap := make(map[*lint.Linter]klarlint.RuleSetting, len(conf.Rules))
			ruleOpts = make(map[lint.Rule]klarlint.RuleSetting, len(conf.Rules))
			for name, opt := range conf.Rules {
				if !strings.ContainsRune(name, '/') {
					linterMap[linterNames[name]] = opt
					continue
				}
				rule, ok := ruleNames[name]
				if !ok {
					linterOrRuleNotFound(name, true)
				}
				ruleOpts[rule] = opt
			}
			linters = maps.All(linterMap)
		} else {
			linters = defaultLintersIter
		}

		lc := r.NewLinterContext(mod, func(r lint.Rule) klarlint.DiagnosticLevel {
			return ruleOpts[r].Level
		})
		for l, linterOpt := range linters {
			// If the level for a linter is overridden, set all rules to that level
			switch linterOpt.Level {
			case klarlint.DefaultLevel:
			case klarlint.SuppressLevel:
				continue // Linter is disabled
			default:
				for _, rule := range l.Rules {
					if _, ok := ruleOpts[rule]; !ok {
						ruleOpts[rule] = klarlint.RuleSetting{Level: linterOpt.Level}
					}
				}
			}
			wg.Go(func() {
				switch err := runLinter(l, lc, ruleOpts, linterOpt.Options).(type) {
				case nil:
				case *configError:
					err.modPath = mod.Path
					errCh <- err
				default:
					// Wrap in a lintError so we can know where it came from
					errCh <- lintError{modPath: mod.Path, error: err}
				}
			})
		}
	}
	wg.Wait()
	close(errCh)
	close(r.Diagnostics)
	return r.Diagnostics, errCh
}

func defaultLintersIter(yield func(*lint.Linter, klarlint.RuleSetting) bool) {
	rs := klarlint.RuleSetting{Level: klarlint.DefaultLevel}
	for _, l := range suite.DefaultLinters {
		if !yield(l, rs) {
			return
		}
	}
}

func runLinter(l *lint.Linter, lc *lint.LinterContext,
	ruleOpts map[lint.Rule]klarlint.RuleSetting, linterOpt klon.RawValue,
) error {
	ls := l.Settings()
	err, warnOnly := decodeKlonValue(linterOpt, ls.Linter)
	if err != nil && !warnOnly {
		return err
	}
	for rule, opts := range ruleOpts {
		if rule.Linter != l {
			continue // Rule from a different linter
		}
		target, ok := ls.RuleSettings[rule]
		if !ok {
			// The rule doesn't accept settings
			// TODO: Show the location in the file. This requires the file path
			// of the configuration that defined it.
			return fmt.Errorf("The %q rule doesn't accept settings", rule)
		}
		err, warnOnly = decodeKlonValue(opts.Options, target)
		if err != nil && !warnOnly {
			return err
		}
		ls.RuleSettings[rule] = target
	}
	return cmp.Or(l.Run(lc, ls), err)
}

func showResults(
	compileWarns []*klarerrs.Error,
	diagCh chan *lint.Diagnostic, errCh chan modulePatherError) {
}

func listLintersAndRules() {}
