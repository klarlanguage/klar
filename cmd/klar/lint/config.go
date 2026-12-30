package lint

import (
	"strings"

	"github.com/klarlanguage/klar/internal/build"
	"github.com/klarlanguage/klar/internal/cli"
	"github.com/klarlanguage/klar/internal/config/klarlint"
	"github.com/klarlanguage/klar/pkg/klon"
	"github.com/klarlanguage/klar/pkg/lint"
	"github.com/klarlanguage/klar/pkg/lint/suite"
)

type configChain struct {
	id      int
	configs []*klarlint.Config
}

func getModuleConfigs(mods []*build.Module) map[*build.Module]*klarlint.Config {
	// 1. Walk the filesystem for klar.lint configs and parse them
	chains := make(map[*build.Module]configChain, len(mods))

	// 2. Merge configs for each module based on precedence rules
	cache := make(map[int]*klarlint.Config)
	merged := make(map[*build.Module]*klarlint.Config, len(mods))
	for mod, chain := range chains {
		if mergedConf, ok := cache[chain.id]; ok {
			merged[mod] = mergedConf
			continue
		}
		mergedConf := mergeConfigs(mod.Path, chain)
		merged[mod], cache[chain.id] = mergedConf, mergedConf
	}
	return merged
}

func mergeConfigs(path string, chain configChain) *klarlint.Config {
	// The last item in chain.configs is the closest to the module
	return &klarlint.Config{}
}

// getLinters returns a map of all linters referenced in configs and their names.
// TODO: Accept external linters
func getLinters(configs map[*build.Module]*klarlint.Config) (
	linters map[string]*lint.Linter, rules map[string]lint.Rule,
) {
	// Convert the suite into a map
	defaultLinters := make(map[string]*lint.Linter, len(suite.DefaultLinters))
	for _, l := range suite.DefaultLinters {
		defaultLinters[l.Name] = l
	}

	linters = make(map[string]*lint.Linter)
	rules = make(map[string]lint.Rule)
	for _, conf := range configs {
		for name := range conf.Rules {
			// Don't add disabled linters or rules, though they may be enabled in a
			// different configuration
			if conf.Rules[name].Level == klarlint.SuppressLevel {
				continue
			}

			// Rule references contain a slash (<linter>/<rule-name>)
			// If the linter isn't enabled explicitly, all of its other rules will
			// be disabled for the current configuration.
			var ok bool
			var disableRulesExcept string
			if name, disableRulesExcept, ok = strings.Cut(name, "/"); ok {
				if _, ok := conf.Rules[name]; ok {
					disableRulesExcept = "" // The linter IS explicitly enabled
				}
			}

			// Already have a linter loaded
			if l, ok := linters[name]; ok {
				// We may still have to disable the other rules
				if disableRulesExcept == "" {
					continue
				}
				for _, rule := range l.Rules {
					ruleStr := rule.String()
					if _, ok := conf.Rules[ruleStr]; !ok && disableRulesExcept != ruleStr {
						conf.Rules[ruleStr] = klarlint.RuleSetting{
							Level: klarlint.SuppressLevel,
						}
					}
				}
				continue
			}

			// Find a linter or category from the suite
			l, ok := defaultLinters[name]
			if !ok {
				// Might be a category
				if al, ok := suite.Categories[name]; ok {
					l = al.Linter()
				}
			}
			if l == nil {
				linterOrRuleNotFound(name, false)
			}
			linters[name] = l

			// Add the linter's rules
			for _, rule := range l.Rules {
				ruleStr := rule.String()
				rules[ruleStr] = rule

				// If this linter came from a rule, disable the other rules in the configuration
				if disableRulesExcept != "" && disableRulesExcept != ruleStr {
					if _, ok := conf.Rules[ruleStr]; !ok {
						conf.Rules[ruleStr] = klarlint.RuleSetting{
							Level: klarlint.SuppressLevel,
						}
					}
				}
			}
		}
	}
	return linters, rules
}

func linterOrRuleNotFound(name string, isRule bool) {
	kind := "linter or category"
	if isRule {
		kind = "rule"
	}
	cli.ColorErrorfln(
		"<**>I couldn't find a %s named <c!>%s</**>\n\nRun <c>klar lint --list</c> for a list of available ones.",
		kind, name,
	)
	cli.Exit(1)
}

type configError struct {
	warnOnly bool
	errors   []*klon.Error
	modPath  string
}

func decodeKlonValue(rv klon.RawValue, target any) (err error, warnOnly bool) {
	err = klarlint.Context.UnmarshallDocument(rv.ToDocument(), &target)
	warn := klarlint.Context.Warnings
	klarlint.Context.Warnings = klarlint.Context.Warnings[len(warn):]
	switch {
	case err != nil:
		klonErr, ok := err.(*klon.Error)
		if !ok {
			return err, false
		}
		return &configError{errors: append(warn, klonErr)}, false
	case len(warn) > 0:
		return &configError{warnOnly: true, errors: warn}, true
	}
	return nil, false
}

func (ce *configError) Error() string {
	var b strings.Builder
	b.WriteString(ce.errors[0].Error())
	for _, err := range ce.errors[1:] {
		b.WriteByte('\n')
		b.WriteString(err.Error())
	}
	return b.String()
}

func (ce *configError) ModulePath() string { return ce.modPath }
