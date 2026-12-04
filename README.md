# go-interp

A tree-walking interpreter for lavaCrypt, a small, dynamically typed language, written in Go.

## Supported

- **Values:** numbers (64-bit floats), `true`, `false`, `null`
- **Operators:** `+ - * /`, `< > <= >=`, `== !=`, prefix `-` and `!`, and grouping with `( )`.
  `&&` and `||` short-circuit and always give `true` or `false`. Only `false` and `null` are falsy.
- **Variables:** `let x = 1;` declares and `x = 2;` assigns. Every `{ }` block is a new scope,
  where a `let` shadows an outer variable until the block ends.
- **Statements:** `let`, assignment, expression statements, `{ }` blocks,
  `if cond { } else if cond { } else { }` and `while cond { }`. Conditions need no brackets, and
  each loop iteration runs its body in a new scope.
- **Comments:** `//` to the end of the line
- **Syntax errors:** all of them are reported at once, each with its `line:col`
- **Runtime errors:** for example `1 + true;`. The first one stops the program and is reported
  with its `line:col`.
- **Parsing:** two strategies, Pratt (used by the REPL) and recursive descent
- **REPL:** `go run .`. Variables persist from one line to the next, including after an error.

`return` parses but doesn't run yet. [SPEC.md](SPEC.md) describes the full language and
what's planned.
