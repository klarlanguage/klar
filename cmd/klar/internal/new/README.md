# `klar new`

## Template repository

See https://github.com/klarlanguage/template-project for the most up-to-date tree.

```
https://github.com/klarlanguage/template-project
├── command
│   ├── cmd
│   │   └── %cmdName
│   │       ├── main.klar
│   │       └── main.test.klar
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
│   ├── .gitignore
│   └── klarbuild
│       └── klar.build
├── library
│   ├── glas.pack
│   ├── README.md
│   ├── src
│   │   └── %name
│   │       └── %name.klar
│   └── test
│       └── %name.test.klar
└── README.md
```

### What to focus on

1. The base project
    - `command/` - Base project for commands
    - `library/` - Base project for libraries
2. Extras
    - `extras/klarbuild` - Contains the base `klar.build` configuration. Added to the root of the new project, if enabled.
    - `extras/github-ci` - Contains a GitHub Actions workflow. Added if enabled during the wizard.
3. `README.md` and `.gitignore` in the top-level, regardless of the package type
4. `LICENSE` - Not in the tree above, but will be fetched from elsewhere into the root of the project.
5. `**/test/` and `**/*.test.klar` files - Should be deleted when generating tests are disabled.

## Template variables

These variables are used in file contents and paths, and are substituted during project scaffolding.

- `%name` - Name of the module, in lowercase; derived from `%pkgName`
- `%pkgName` - Name of the Glas package, which may be in camelCase
- `%cmdName` - Name of the command provided by the package, in kebab-case; derived from `%pkgName`
- `%license` - Name of the license, such as `MIT` or `Apache-2.0`
- `%klarVersion` - Current version of the Klar compiler, used as the package's minimum compiler version.
