package build

import (
	"github.com/klarlanguage/klar/internal/config/klarbuild"
	"github.com/klarlanguage/klar/internal/klarerrs"
)

type KlarBuildConfig struct {
	*klarbuild.File
	Path         string
	warningModes map[klarerrs.Code]WarnLevel
}

func (c *Compiler) parseKlarBuild(path string) (*KlarBuildConfig, error) {
	conf, warn, err := klarbuild.Parse(path)
	if err != nil {
	}
	c.PrintKlonWarnings(warn, path)
	kb := &KlarBuildConfig{
		File: conf,
		Path: path,
	}
	// Create warning level map based on `suppressWarnings` and `warningsAsErrors`
	if len(kb.WarningsAsErrors) == 0 && len(kb.SuppressWarnings) == 0 {
		return kb, nil
	}
	kb.warningModes = make(
		map[klarerrs.Code]WarnLevel, len(kb.WarningsAsErrors)+len(kb.SuppressWarnings),
	)
	for _, code := range kb.WarningsAsErrors {
		kb.warningModes[code] = WarningAsError
	}
	for _, code := range kb.SuppressWarnings {
		kb.warningModes[code] = SuppressWarning
	}
	return kb, nil
}

func (kb *KlarBuildConfig) WarningLevel(code klarerrs.Code) WarnLevel {
	if kb == nil {
		return 0
	}
	return kb.warningModes[code]
}
