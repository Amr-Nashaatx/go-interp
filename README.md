# go-interp

A tree-walking interpreter for a small, dynamically typed language, written in Go.

## Supported

- **Values:** numbers (64-bit floats), `true`, `false`, `null`
- **Operators:** `+ - * /`, `< > <= >=`, `== !=`, prefix `-` and `!`, and grouping with `( )`.
  Only `false` and `null` are falsy.
- **Statements:** expression statements and `{ }` blocks
- **Comments:** `//` to the end of the line
- **Syntax errors:** all of them are reported at once, each with its `line:col`
- **Runtime errors:** for example `1 + true;`. The first one stops the program and is reported
  with its `line:col`.
- **Parsing:** two strategies, Pratt (used by the REPL) and recursive descent
- **REPL:** `go run .`

`let` and `return` parse but don't run yet. [SPEC.md](SPEC.md) describes the full language and
what's planned.
