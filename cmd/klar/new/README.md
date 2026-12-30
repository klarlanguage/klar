# `klar new`

This command scaffolds a new project, asking the user a few questions about the project. You can also pass CLI flags to skip the wizard (pass the `--name` flag at the minimum, as well as other flags).

Inspired by JavaScript CLIs, including:

- [`npm init`]
- [`create-vite`]
- [`sv`]

...as well as `zig init` and `gleam new` outside of JavaScript.

## Template repository

The files added into new projects come from a [template repository](https://github.com/klarlanguage/template-project) we maintain on GitHub. The repository is downloaded when `klar new` is first run, and is updated by `klar upgrade`. On Linux, it's located at `~/.local/share/klar/packageTemplate`. In the future, we'll let users customize the template to suit their needs.

It contains:

- Two separate trees for libraries and commands/executables
- Placeholder files to help users get started
- À la carte "extras" that can be added to the project when asked for

See https://github.com/klarlanguage/template-project for the most up-to-date tree.

```
https://github.com/klarlanguage/template-project
├── command
│   ├── cmd
│   │   └── %cmdName
│   │       ├── main.klar
│   │       └── main.test.klar
│   ├── .gitignore -> ../library/.gitignore
│   ├── glas.pack
│   ├── README.md
│   └── src
│       ├── %name
│       │   └── %name.klar
│       └── test
│           └── %name.test.klar
├── extras
│   ├── github-ci
│   │   └── .github
│   │       └── workflows
│   │           └── test.yml
│   └── klarbuild
│       └── klar.build
├── library
│   ├── .gitignore
│   ├── glas.pack
│   ├── README.md
│   ├── src
│   │   └── %name
│   │       └── %name.klar
│   └── test
│       └── %name.test.klar
└── README.md
```

## What to focus on

Here are the parts added from the template to create the project:

1. The base project
    - `command/` - Base project for commands
    - `library/` - Base project for libraries
2. Extras
    - `extras/klarbuild` - Contains the base `klar.build` configuration. Added to the root of the new project, if enabled.
    - `extras/github-ci` - Contains a GitHub Actions workflow. Added if enabled during the wizard.
3. `README.md` in the top-level, regardless of the package type
4. `LICENSE` - Not in the tree above, but will be fetched from elsewhere into the root of the project.
5. `**/test/` and `**/*.test.klar` files - Should be deleted when generating tests are disabled.

## Template variables

These variables are used in file contents and paths, and are substituted during project scaffolding.

- `%name` - Name of the module, in lowercase; derived from `%pkgName`
- `%pkgName` - Name of the Glas package, which may be in camelCase
- `%cmdName` - Name of the command provided by the package, in kebab-case; derived from `%pkgName`
- `%license` - Name of the license, such as `MIT` or `Apache-2.0`
- `%klarVersion` - Current version of the Klar compiler, used as the package's minimum compiler version.

## Updating

The template repo is updated by `klar upgrade`. When downloaded by `klar new`, a `.revision` file with the downloaded revision is written inside.
