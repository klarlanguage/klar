# Hover

KlarLS can show hover information for specific AST expressions to show documentation and useful information. The scenarios where KlarLS will show hovers are listed below for each type of file.

## Klar files

Hovers will show for:

- All identifiers at the token level
- Regex components, to explain them (e.g. character classes)
- Pipeline arrows (`|>`), to show the type being passed
- Struct shorthand literals, list, tuple, and map literals; to show the type
- Numbers in non-decimal formats or with exponents, to show the different formats
    - Maybe this could include decimal numbers
- Relational operators (`==`), to show the type being compared
- String character escapes, to explain them
- `return` keyword, to show the type being returned
- Symbols in (doc) comments
- Rests (`...`) to show what fields/items they include
- Brackets in slice expressions (`[...]`), when the value is constant or a tuple
- Constants with computed values (e.g. arithmetic, strings with interpolations), to show the actual value
- Variadic types (the `...`), to show that it is a list of the type before it
- `go` expressions, to show the task type
- `await` and `!!` expressions, to show the type

## Klon files

- Keys, to show expected type and description
- Strings escapes and numbers, same as Klar
- Key-paths, to show a nested visualization
- Variables, to show the value and description (comment above)
- Symbol references in comments
- Strings that contain variable interpolations, to show the actual value
- Classes, to show documentation

### Manifests

Additionally:

- Dependencies, to show the description and latest version
