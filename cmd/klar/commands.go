package main

import (
	"github.com/klarlanguage/klar/cmd/klar/internal/build"
	"github.com/klarlanguage/klar/cmd/klar/internal/clean"
	"github.com/klarlanguage/klar/cmd/klar/internal/format"
	"github.com/klarlanguage/klar/cmd/klar/internal/help"
	"github.com/klarlanguage/klar/cmd/klar/internal/lint"
	"github.com/klarlanguage/klar/cmd/klar/internal/lsp"
	klarnew "github.com/klarlanguage/klar/cmd/klar/internal/new"
	"github.com/klarlanguage/klar/cmd/klar/internal/repl"
	"github.com/klarlanguage/klar/cmd/klar/internal/run"
	"github.com/klarlanguage/klar/cmd/klar/internal/test"
	"github.com/klarlanguage/klar/cmd/klar/internal/upgrade"
	"github.com/klarlanguage/klar/cmd/klar/internal/zen"
	"github.com/klarlanguage/klar/internal/command"
)

var Commands = map[string]*command.Command{
	"build": {
		ShortDescription: "Compile a project to JavaScript",
		LongDescription:  build.LongDescription,
		SeeAlso:          s{"run", "test", "check"},
		Flags:            build.Flags,
		Run:              build.Run,
		Examples: []command.ExampleCmd{
			// TODO: Give these example projects creative names
			{"build", nil, nil, "Build the current project to the default output directory"},
			{"build", s{"./src/foo"}, s{"-t", "node"}, "Build the module at src/foo for Node with default settings"},
			{"build", s{"-"}, s{"-o", "index.js"}, "Read a script from standard input and compile it to index.js"},
			{"build", s{"@foo.bar.baz"}, s{"-v"}, "Compile the module foo.bar.baz with default settings and verbose output"},
		},
	},
	"repl": {
		ShortDescription: "Start an interactive REPL session with Klar",
		LongDescription:  repl.LongDescription,
		Run:              repl.Run,
		SeeAlso:          s{"run", "build"},
	},
	"run": {
		ShortDescription: "Run a Klar project, file, or module",
		LongDescription:  run.LongDescription,
		Flags:            run.Flags,
		Run:              run.Run,
		SeeAlso:          s{"build", "test"},
	},
	"help": {
		ShortDescription: "Get help on the Klar CLI",
		LongDescription:  help.LongDescription,
		Run:              help.Run,
		Flags:            help.Flags,
		Examples: []command.ExampleCmd{
			{"help", s{"help"}, nil, "Show a description and usage for the 'klar help' command"},
			{"help", s{"build"}, nil, "Get help on the 'build' command"},
			{"help", s{"js"}, nil, "Not just commands are supported (show info about JavaScript compilation)"},
		},
	},
	"clean": {
		ShortDescription: "Clean build cache",
		LongDescription:  clean.LongDescription,
		SeeAlso:          s{"build", "upgrade"},
		Run:              clean.Run,
		Flags:            clean.Flags,
	},
	"zen": {
		ShortDescription: "Show the Zen of Klar",
		LongDescription:  zen.LongDescription,
		Run:              zen.Run,
		SeeAlso:          s{"help"},
	},
	"new": {
		ShortDescription: "Create a new Klar project",
		LongDescription:  klarnew.LongDescription,
		Flags:            klarnew.Flags,
		Run:              klarnew.Run,
		SeeAlso:          s{"run", "new", "repl"},
		Examples: []command.ExampleCmd{
			{"new", nil, nil, "Interactively create a new project in the current folder"},
			{"new", s{"myProject"}, nil, "Create a new project in the 'myProject' folder"},
			{"new", s{"pkg/foo"}, nil, "Add a new package in the current project"},
			{"new", nil, s{"--type", "library", "--add-tests"}, "Create a new library in the current folder, with template tests"},
		},
	},
	"format": {
		ShortDescription: "Format source code",
		Run:              format.Run,
		LongDescription:  format.LongDescription,
		Flags:            format.Flags,
	},
	"lint": {
		ShortDescription: "Check your code for correctness",
		Run:              lint.Run,
		LongDescription:  lint.LongDescription,
		Flags:            lint.Flags,
	},
	"test": {
		ShortDescription: "Run tests for a Klar project",
		Run:              test.Run,
		LongDescription:  test.LongDescription,
		Flags:            test.Flags,
	},
	"upgrade": {
		ShortDescription: "Upgrade Klar to the latest version",
		Run:              upgrade.Run,
		LongDescription:  upgrade.LongDescription,
		Flags:            upgrade.Flags,
	},
	"lsp": {
		ShortDescription: "Start the Klar Language Server (for IDEs only)",
		Run:              lsp.Run,
		LongDescription:  lsp.LongDescription,
		Flags:            lsp.Flags,
	},
}

var Aliases = map[string]string{
	"b":     "build",
	"r":     "run",
	"t":     "test",
	"l":     "lint",
	"up":    "upgrade",
	"check": "lint",
	"fmt":   "format",
}

type s = []string

// Set command names
func init() {
	for name, cmd := range Commands {
		cmd.Name = name
	}
}

func setCommands() {
	command.Commands = Commands
	command.Aliases = Aliases
}
