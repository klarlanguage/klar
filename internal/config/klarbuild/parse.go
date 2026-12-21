package klarbuild

import (
	"github.com/klarlanguage/klar/internal/config"
	"github.com/klarlanguage/klar/pkg/klon"
)

func Parse(path string) (conf *File, warn []*klon.Error, err error) {
	conf = &File{Configuration: Configuration{}}
	if warn, err = config.ReadFromFile(path, &conf, Context); err != nil {
		return conf, warn, err
	}
	return conf, warn, nil
}

// Default returns the default build configuration.
func Default() *File { return &File{Configuration: Configuration{}} }

var Context = &klon.Context{
	Enums: map[string]map[string]any{
		"ExhaustivenessOption": {
			"none":         NoExhaustiveness,
			"all":          AllExhaustiveness,
			"exceptResult": AllExhaustivenessExceptResult,
			"enumsOnly":    EnumExhaustiveness,
		},
		"CheckedAssertionOption": {
			"true":         AllowAssertions,
			"false":        DisallowAssertions,
			"withComments": AllowAssertionsWithComments,
		},
		"BundleMode": BundleModes,
		"GlobalType": {
			"object":   GlobalObject,
			"string":   GlobalString,
			"number":   GlobalNumber,
			"function": GlobalFunction,
			"Array":    GlobalArray,
			"boolean":  GlobalBoolean,
			"Error":    GlobalError,
			"null":     GlobalNull,
			"const":    GlobalConst,
		},
		"SourceMapMode": {
			"false":  SourceMapDisabled,
			"true":   SourceMapEnabled,
			"inline": SourceMapInline,
		},
		"JSSemanticsMode": {
			"klar":   KlarSemantics,
			"native": NativeSemantics,
		},
	},
}

var BundleModes = map[string]any{
	"off":       BundleOff,
	"false":     BundleOff,
	"source":    BundleSource,
	"perModule": BundlePerModule,
	"all":       BundleStd,
	"true":      BundleStd,
}

// Overrides describes the overrides made to a klar.build configuration.
type Overrides uint16

const (
	DeclarationOverriden Overrides = 1 << iota
	DeclarationPathOverriden
	MinifyOverriden
	SourcemapOverriden
	JSDocOverriden
	CopyNodeModulesOverriden
	BannerOverriden
	BundleOverriden
	TargetOverriden
	WarningsAsErrorsOverriden
	SuppressWarningsOverriden
)
