<p align="center">
  <img src="assets/lavacrypt-logo.jpg" alt="lavaCrypt programming language" width="640">
</p>

# go-interp

A tree-walking interpreter for lavaCrypt, a small, dynamically typed language, written in Go.

```
>>let s = 0;
>>for let i = 1; i <= 4; i = i + 1 { s = s + i; }
>>s
10
```

## Supported

- **Values:** numbers (64-bit floats), `true`, `false`, `null`
- **Operators:** `+ - * /`, `< > <= >=`, `== !=`, prefix `-` and `!`, and grouping with `( )`.
  `&&` and `||` short-circuit and always give `true` or `false`. Only `false` and `null` are falsy.
- **Variables:** `let x = 1;` declares and `x = 2;` assigns. Every `{ }` block is a new scope,
  where a `let` shadows an outer variable until the block ends.
- **Statements:** `let`, assignment, expression statements and `{ }` blocks
- **Control flow:** conditions need no brackets, and bodies are always blocks.
  - `if cond { } else if cond { } else { }`
  - `while cond { }`
  - `for init; cond; update { }`, where any clause may be empty and a missing condition is
    `true`. The init's variable belongs to the loop, and each iteration runs the body in a new
    scope.
- **Comments:** `//` to the end of the line
- **Syntax errors:** all of them are reported at once, each with its `line:col`
- **Runtime errors:** for example `1 + true;`. The first one stops the program and is reported
  with its `line:col`.
- **Parsing:** two strategies, Pratt (used by the REPL) and recursive descent
- **REPL:** `go run .`. Variables persist from one line to the next, including after an error. The
  last expression on a line may leave out its `;`, so `1 + 2` works. Statements like `x = 1` still
  need it, and so does everything in a file.

`return` parses but doesn't run yet. [SPEC.md](SPEC.md) describes the full language and
what's planned.
