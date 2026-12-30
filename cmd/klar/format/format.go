package format

import (
	"github.com/klarlanguage/klar/pkg/argparse"
	"github.com/klarlanguage/klar/pkg/format"
)

func Run(c *argparse.Parser) {}

var Flags = argparse.NewParser("[inputs...]").
	StringFlag("config", "Path to a 'klar.format' configuration", "path", "", "c").
	BoolFlag("check", "Check to see if all files are formatted (exit with code 3 if not) instead of writing them", false).
	BoolFlag("write", "Replace the unformatted files", true, "w").
	EnumFlag("stdin-type", "File type of the text from standard input ('-')", "type", map[string]any{
		"klar":      format.KlarFile,
		"klon":      format.KlonFile,
		"glas.lock": format.GlasLockFile,
		"glas.pack": format.KlonFile, "klar.build": format.KlonFile,
		"klar.format": format.KlonFile, "klar.lint": format.KlonFile,
	}, "klar")

const LongDescription = `Formats the provided Klar, Klon, and 'glas.lock' files using KlarFormat. The files that were changed are listed, and a grade is given based on how formatted your files are and their original style.

An input may be:
  - A directory, to format all the files inside.
  - A glob pattern. Use a pattern beginning with '!' to exclude certain files.
  - '-', to format the text from standard input. The file type can be specified using '--stdin-type'.

'klar.format' configurations in your project, specific modules, or at a specific path using the '--config' flag, are used to format the provided inputs. If none exist, the default style is used.

By default, formatted versions of files are written to disk. The '--write' flag can be used to override this.`
