package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/klarlanguage/klar/pkg/klon"
	"github.com/klarlanguage/klar/pkg/klon/klonerrs"
	"github.com/klarlanguage/klar/pkg/klon/klonflags"
)

const DefaultKlonFlags = klonflags.NoUnknownFields

func ReadFromFile[T any](path string, config *T, ctx *klon.Context) (warn []*klon.Error, err error) {
	var fr *os.File
	fr, err = os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fr.Close()

	if ctx == nil {
		ctx = klon.NewContext()
	}
	ctx.SetWarningKinds(klonerrs.ErrFieldNotFound)

	err = ctx.UnmarshallRead(fr, config, DefaultKlonFlags)
	warn = ctx.Warnings
	ctx.Warnings = ctx.Warnings[len(ctx.Warnings):] // Clear warnings for next time
	return warn, err
}

const KlonIndentSize = 4

// It is recommended to write an AST to a file, rather than a struct directly.
func WriteToFile[T any](path string, config T, ctx *klon.Context) (err error) {
	_ = ctx
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()
	return klon.MarshallWrite(config, KlonIndentSize, f)
}

// ResolveAndMerge checks for a config with the provided base name, configName, in the
// current directory. If found, the config path is passed to the parsed function.
// ResolveAndMerge merges the parsed config with the current config (*curr), and
// mutates the curr pointer. The merged configuration and its path, along with any
// errors that occurred while parsing or resolving the config, are returned. If
// no new config was found, ResolveAndMerge returns a nil Config.
func ResolveAndMerge[Config any](
	curr *Config, configName string,
	dir string, parse func(configPath string) (Config, error),
) (path string, c Config, err error) {
	path = filepath.Join(dir, configName)

	// Check if a config exists at this path
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// No new config
			return "", c, nil
		}
		return "", c, err
	}

	conf, err := parse(path)
	if err != nil {
		// Don't return zero values for debugging and detailing errors
		return path, conf, err
	}

	// TODO: Merge, either by taking a merge function, or via Klon (pass the
	// previous config to the parse function)
	*curr = conf
	return path, conf, nil
}
