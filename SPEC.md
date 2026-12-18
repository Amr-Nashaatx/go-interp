# lavaCrypt spec

What lavaCrypt is, how it runs, and how every part of it behaves, including the parts not built
yet. It is informal on purpose: rules in plain words, with an example wherever one says it better.

Anything not built yet is marked **(planned)**. A planned rule is a proposal until it is built,
and the ones still worth arguing about are listed under [Open questions](#open-questions). When
building something settles a rule, update this file in the same commit.

## 1. Overview

| | |
|---|---|
| Kind | Imperative, with first-class functions |
| Typing | **Dynamic:** types are checked while the program runs, not before. **Strong:** no implicit conversions, so `1 + true` is an error |
| Scope | Lexical, and every block is a scope |
| Functions | Values like any other, and they close over the variables around them |
| Memory | Automatic. A garbage collector frees what the program can no longer reach |
| Syntax | C family: braces, semicolons, `//` comments |
| Implementation | Compiled to bytecode, which a stack-based virtual machine runs. A tree-walking interpreter comes first and stays as the reference |

```
let fib = fn(n) {
  if n < 2 {
    return n;
  }
  return fib(n - 1) + fib(n - 2);
};
print(fib(20));   // 6765
```

### Principles

When this file doesn't answer a question, pick the answer that keeps these true.

1. **One way to do each thing.** One number type, one loop, one way to write a function.
2. **No implicit conversions.** An operator works on the types it is defined for, and anything else
   is a runtime error.
3. **Errors are loud and located.** Every error carries a `line:col` position, and a program with a
   syntax error never runs.
4. **Familiar to a Go programmer.** Braces, `&&` and `||`, `if cond { … }`.

## 2. How it runs

**Compiled or interpreted?** Both, in the way Python and Lua are. A program is compiled to
bytecode, and a virtual machine then interprets that bytecode. The compiling happens in memory every
time the program runs: nothing is written to disk, there is no separate build step, and no machine
code is produced.

```
source text
  │  scanner
  ▼
tokens
  │  parser
  ▼
abstract syntax tree (AST)
  ├──► tree-walking interpreter: evaluates the tree directly        built first
  │
  └──► compiler ──► bytecode ──► virtual machine runs it            (planned)
```

- **The scanner** turns characters into tokens, and **the parser** turns tokens into a tree. Both
  are built.
- **The tree-walking interpreter** runs a program by walking its tree, evaluating each node. It is
  the simplest correct way to run the language, so it is built first and becomes the reference.
- **The compiler** (planned) walks the same tree and emits bytecode. **The virtual machine**
  (planned) runs it. Once it exists the VM is the default, and every test program must give the
  same result under both.
- Before anything runs, a **resolver** pass (planned) works out which declaration each name refers
  to, and reports some errors early.

### Bytecode (planned)

- Each function compiles to a **chunk**, which holds three things:
  - a byte array of instructions;
  - a **constant pool** for the numbers, strings and nested functions in the source;
  - a line table that maps each instruction back to its source line, for error messages.
- An instruction is a one-byte **opcode** followed by its operands, such as an index into the
  constant pool.
- The VM is a **stack machine**. Instructions pop their inputs off a value stack and push their
  results. `1 + 2 * 3` compiles to:

  ```
  CONSTANT 0    push 1
  CONSTANT 1    push 2
  CONSTANT 2    push 3
  MULTIPLY      pop 3 and 2, push 6
  ADD           pop 6 and 1, push 7
  ```

- `if`, `while`, `&&` and `||` compile to jumps.
- A local variable becomes a numbered slot in its function's call frame, worked out at compile
  time, so the VM never looks a name up while running.
- Every call pushes a **call frame**. Closures reach captured variables through **upvalues**.
- The exact instruction set and its encoding are designed when the VM is built.

### Memory

- **Values** (numbers, booleans, null) are stored directly wherever they are kept: in a variable, on
  the stack, in an array. Making one never allocates memory.
- **Objects** (strings, arrays, hashes, functions, closures) live on a heap. Each one has an
  identity: two references can point to the same object.
- In the tree-walking interpreter, objects are ordinary Go values and Go's garbage collector frees
  them.
- In the VM (planned), the VM owns its heap: an arena of objects referenced by index. A
  **mark-and-sweep garbage collector** frees every object that can no longer be reached from the
  roots: the value stack, the globals, the call frames, and the captured variables.
- Hashes use the language's own hash table (planned), not Go's `map`. Strings are interned (planned)
  in the VM, so comparing two strings is a single comparison.
- A program never frees memory itself.

## 3. Tokens

- Whitespace (space, tab, carriage return, newline) separates tokens and is otherwise ignored.
- `//` starts a comment that runs to the end of the line.
- The longest match wins: `<=` is one token, never `<` then `=`.
- A character that can't start any token is a syntax error.

| Token | Spelling |
|---|---|
| `IDENT` | an ASCII letter or `_`, then any mix of letters, digits and `_`. Case matters |
| `NUMBER` | digits, optionally followed by `.` and more digits: `0`, `42`, `3.14`. No leading or trailing dot and no exponent. A minus sign is an operator, not part of the number |
| `STRING` (planned) | text in double quotes, with the escapes `\"` `\\` `\n` `\t` |
| keywords | `let` `fn` `if` `else` `while` `for` `return` `true` `false` `null` |
| operators | `+ - * / ! = == != < > <= >= && \|\|` |
| punctuation | `( ) { } , ;`; planned: `[ ] :` |

## 4. Grammar

Notation: `rule → definition ;`. A `lowercase` word is another rule, a `CAPITALS` word is a token
type, `"text"` is a token spelled exactly that way, `|` means "or", and `*` `+` `?` mean "zero or
more", "one or more" and "optional". Rules marked `(planned)` aren't built yet.

```
program     → statement* EOF ;

statement   → letStmt
            | fnDecl                                         (planned)
            | assignStmt
            | ifStmt
            | whileStmt
            | forStmt
            | returnStmt
            | block
            | exprStmt ;

letStmt     → "let" IDENT "=" expression ";" ;
fnDecl      → "fn" IDENT "(" parameters? ")" block ;         (planned)
assignStmt  → target "=" expression ";" ;
target      → IDENT | "(" target ")" ;
ifStmt      → "if" expression block
              ( "else" ( ifStmt | block ) )? ;
whileStmt   → "while" expression block ;
forStmt     → "for" forInit? ";" expression? ";" simple? block ;
forInit     → "let" IDENT "=" expression | simple ;
simple      → target "=" expression | expression ;
returnStmt  → "return" expression ";" ;
block       → "{" statement* "}" ;
exprStmt    → expression ";" ;

expression  → or ;
or          → and ( "||" and )* ;
and         → equality ( "&&" equality )* ;
equality    → comparison ( ( "==" | "!=" ) comparison )* ;
comparison  → term ( ( "<" | ">" | "<=" | ">=" ) term )* ;
term        → factor ( ( "+" | "-" ) factor )* ;
factor      → unary ( ( "*" | "/" ) unary )* ;
unary       → ( "!" | "-" ) unary
            | call ;
call        → primary ( "(" arguments? ")"
                      | "[" expression "]" )* ;              (planned)
arguments   → expression ( "," expression )* ;               (planned)

primary     → NUMBER
            | IDENT
            | "(" expression ")"
            | "true" | "false" | "null"
            | STRING                                         (planned)
            | function                                       (planned)
            | array                                          (planned)
            | hash ;                                         (planned)

function    → "fn" "(" parameters? ")" block ;               (planned)
parameters  → IDENT ( "," IDENT )* ;                         (planned)
array       → "[" ( expression ( "," expression )* )? "]" ;  (planned)
hash        → "{" ( pair ( "," pair )* )? "}" ;              (planned)
pair        → expression ":" expression ;                    (planned)
```

Until calls and indexing are built, `unary` goes straight to `primary`.

How to read it:

- **Precedence:** rules are listed loosest first, so `*` binds tighter than `+`, and `+` tighter
  than `==`. Every binary operator is left-associative: `a - b - c` means `(a - b) - c`.
- **Prefix and infix `-`:** a `-` where an operand is expected is negation. After a complete
  operand, it is subtraction.
- **`{` at the start of a statement always opens a block**, so a statement can't begin with a
  hash literal.
- **`fn` at the start of a statement always begins a declaration**, so a name must follow it.
  `fn() { }();` there is a syntax error, `1:3: expected IDENT, found "("`. Write
  `(fn() { })();`. One token of lookahead is enough to tell the two uses of `fn` apart.
- **Parameters** must have different names. `fn(a, a) { }` is a syntax error at the second `a`:
  `duplicate parameter a`.
- **Assignment:** a statement that starts with a name followed by `=` is an assignment. Assignment
  is a statement, not an expression, so `a = b = 1;` is a syntax error.
- **Semicolons:** simple statements end with `;`, and a closing `}` takes none.
- **No parentheses around conditions:** `if x < 1 { … }`. Parentheses are allowed, but they just
  group an expression.
- **`else if`** is `else` followed by another `if` statement.

## 5. Types and values

| Type | Written as | Prints as | Truthy? | Kind |
|---|---|---|---|---|
| number | `3`, `0.1` | `3`, `0.1`, `16777217` | yes, `0` included | value |
| boolean | `true`, `false` | `true`, `false` | only `true` | value |
| null | `null` | `null` | no | value |
| string (planned) | `"hi"` | `"hi"` | yes, `""` included | object |
| array (planned) | `[1, 2]` | `[1, 2]` | yes | object |
| hash (planned) | `{"a": 1}` | `{"a": 1}` | yes | object |
| function (planned) | `fn(x) { return x; }` | `<fn>` | yes | object |

- **Numbers** are 64-bit IEEE 754 floats, which hold every whole number exactly up to 2^53. There
  is no separate integer type. A number prints as the shortest decimal that reads back as the same
  number, and never with an exponent.
- **Truthiness:** only `false` and `null` are falsy. Everything else is truthy.
- **Equality** (`==`): values of different types are never equal, so `1 == true` and
  `null == false` are both `false`. Numbers compare as IEEE floats, so NaN is not equal to itself.
  Strings compare by contents. Arrays, hashes and functions compare by identity: the same object.
- **Strings** are sequences of bytes. Source text is UTF-8, and `len` counts bytes.
- A type's name is the lowercase word in the first column. Runtime error messages use it.

## 6. Expressions

Operands are evaluated left to right, before the operator is applied. Both operands are evaluated
before either is checked, so `true + (1 + false)` reports the inner `+`, not the outer one. A call
evaluates the function first, then its arguments from left to right, and only then checks that
it has a function with the right number of arguments.

| Operator | Operands | Result |
|---|---|---|
| `+` | two numbers, or two strings (planned) | their sum, or the joined string |
| `-` `*` `/` | two numbers | a number. Division follows IEEE: `1 / 0` is `+Inf` and `0 / 0` is `NaN` |
| `<` `>` `<=` `>=` | two numbers | a boolean |
| `==` `!=` | any two values | a boolean, by the equality rule in [Types and values](#5-types-and-values) |
| `-x` | a number | its negation |
| `!x` | any value | `true` if `x` is falsy, otherwise `false` |
| `a && b` | any two values | `false` if `a` is falsy, without evaluating `b`; otherwise whether `b` is truthy |
| `a \|\| b` | any two values | `true` if `a` is truthy, without evaluating `b`; otherwise whether `b` is truthy |
| `f(args)` (planned) | a function | what the function returns |
| `a[i]` (planned) | an array and a number, or a hash and a key | the element, or the value for that key |

Anything else is a runtime error. That includes `a < b < c`: it means `(a < b) < c`, which compares
a boolean with a number.

## 7. Statements and scope

- **`let name = value;`** evaluates `value`, then creates `name` in the current block. If the block
  already has a `name`, that is a runtime error at the start of the statement:
  `1:12: a is already defined in this scope`. An inner block may still shadow an outer name. The
  REPL gets no exception: its globals stay between lines, so `let x = 2;` after `let x = 1;` fails
  there too. Use `x = 2;` to change `x`.
- **`name = value;`** evaluates `value`, then changes the nearest enclosing variable with
  that name. It never creates a variable: assigning to a name with no variable in scope is a
  runtime error. Only a name can be assigned to, and parentheses around it are allowed: `(x) = 1;`
  assigns `x`.
- **Reading a name** with no variable in scope is a runtime error.
- **A block** `{ … }` runs its statements in a new scope. A `let` inside it shadows any outer
  variable with the same name until the block ends.
- **Scope is lexical:** what a name refers to depends on where the code is written, not on who calls
  it.
- **`if cond { … } else { … }`** runs the first block if `cond` is truthy, and the
  `else` block otherwise.
- **`while cond { … }`** runs the block for as long as `cond` is truthy. The condition
  is evaluated before every iteration, in the scope around the loop. Each iteration runs the block
  afresh, in a new scope, so a `let` in the body lasts for one iteration only. There is no
  `break` or `continue`. To leave a loop early, return from the function.
- **`for init; cond; update { … }`** runs `init` once, in a new scope around the loop.
  Then, for as long as `cond` is truthy, it runs the block and then `update`, both inside that
  scope. The block gets a new scope each iteration, as in `while`, and `update` runs beside it,
  not inside it. Any clause may be empty, and a missing `cond` is `true`. Both `;` are required:
  `for cond { … }` is spelled `while`. The loop variable is one variable for the whole loop.
  Whether closures should get one per iteration, as in Go 1.22, is decided when closures arrive.
- **An expression statement** evaluates the expression and discards the result. In the REPL, the
  result is shown, and the last expression statement on a line may leave out its `;`.
  Nothing else may, and files always need it.
- Statements produce no value, and that includes blocks, `if`, `while` and `for`.

```
let x = 1;
{
  let x = 2;   // a new x, shadowing the outer one
  x = 3;       // changes the inner x
}
x;             // 1
```

## 8. Functions and closures (planned)

```
let add = fn(a, b) {
  return a + b;
};
add(1, 2);   // 3
```

- `fn(parameters) { body }` is an expression whose value is a function. A function has no name of
  its own; `let` gives it one.
- **`fn name(parameters) { body }`** at the start of a statement declares a function. It means
  exactly `let name = fn(parameters) { body };`, so it follows `let`'s rules: the name exists from
  that statement on, in the current block, and declaring it again in the same block is an error.
  No `;` follows the body.
- A call runs the body in a new scope, with each parameter bound to its argument. Calling something
  that isn't a function, or passing the wrong number of arguments, is a runtime error at the `(`:
  `expected a function, found number`, `expected 1 argument, found 2`. A function prints as `<fn>`.
- The new scope sits inside the scope the function was created in, not the caller's.
- `return value;` ends the call with that value. A function that reaches the end of its body
  returns `null`. A `return` outside any function body is a syntax error, reported at the
  keyword before the program runs: `1:1: return outside a function`.
- Parameters are ordinary variables, and they can be assigned. The parameters and the top level
  of the body share one scope, so `fn(a) { let a = 2; }` is the redeclaration error. A block inside
  the body may shadow a parameter.
- A function body runs only when the function is called. So a function can use the variable it is
  being assigned to: that is how `fib` calls itself.
- **Closures:** a function keeps the scope it was created in, and it can use that scope's variables
  even after the scope has ended. The variables are shared, not copied:

```
let makeCounter = fn() {
  let count = 0;
  return fn() {
    count = count + 1;
    return count;
  };
};
let next = makeCounter();
next();
print(next());   // 2
```

## 9. Strings, arrays and hashes (planned)

- **Strings:** `+` joins two strings, and `"a" + 1` is a runtime error.
- **Arrays:** `[1, "two", true]`. `a[i]` reads the element at index `i`, counting from 0, and an
  index outside the array is a runtime error. Arrays never change: `push(a, x)` returns a new
  array.
- **Hashes:** `{"name": "Ada", "year": 1843}`. A key must be a string, a number or a boolean.
  `h["name"]` reads a value, and a missing key gives `null`.

## 10. Builtins (planned)

| Builtin | What it does |
|---|---|
| `print(x)` | writes `x` and a newline. A string is written without its quotes |
| `len(x)` | the number of bytes in a string, elements in an array, or keys in a hash |
| `push(a, x)` | a new array: `a` with `x` added at the end |

## 11. Errors

Every error is reported as `line:col: message`. Lines and columns start at 1, and columns count
bytes.

| Kind | When | What happens |
|---|---|---|
| Syntax error | while parsing | every syntax error is reported, in order, and the program doesn't run |
| Resolution error (planned) | after parsing, before running | the program doesn't run. Example: reading a variable in its own initialiser, `{ let a = a; }` |
| Runtime error | while running | the first one stops the program |

A runtime error points at the token that caused it, such as the operator in `1 + true`. Type names
in messages are the lowercase names from [Types and values](#5-types-and-values):

```
1 + true;
// 1:3: expected two numbers for +, found number and boolean

-null;
// 1:1: expected a number for -, found null

{ let y = 1; } y;
// 1:16: undefined variable y
```

Reading or assigning a name with no variable in scope reports `undefined variable <name>`, at the
name.

Assigning to anything other than a name is a syntax error. It is reported at the `=` as
`cannot assign to <target>`, with the target written the way the parser read it: `x + 1 = 2;`
reports `1:7: cannot assign to (x + 1)`.

## 12. Running a program (planned)

- `go run . file` runs a file.
- `go run .` starts a REPL. Type a statement and press Enter; if it is an expression statement, the
  REPL shows its value.

## 13. A longer example (planned)

Functions as values: map, filter and reduce, written in the language itself.

```
let map = fn(xs, f) {
  let out = [];
  let i = 0;
  while i < len(xs) {
    out = push(out, f(xs[i]));
    i = i + 1;
  }
  return out;
};

let filter = fn(xs, keep) {
  let out = [];
  let i = 0;
  while i < len(xs) {
    if keep(xs[i]) {
      out = push(out, xs[i]);
    }
    i = i + 1;
  }
  return out;
};

let reduce = fn(xs, f, acc) {
  let i = 0;
  while i < len(xs) {
    acc = f(acc, xs[i]);
    i = i + 1;
  }
  return acc;
};

let squares = map([1, 2, 3, 4, 5], fn(x) { return x * x; });
let big = filter(squares, fn(x) { return x > 5; });
print(big);                                          // [9, 16, 25]
print(reduce(big, fn(a, b) { return a + b; }, 0));   // 50
```

## Status

| Part | Status |
|---|---|
| Scanner, parser, syntax errors | Built |
| Number, boolean and null values | Built |
| Tree-walking interpreter: expressions, `true` `false` `null`, runtime errors, REPL | Built |
| Variables, assignment and block scope | Built |
| `if` `while` `&&` `\|\|` | Built |
| `for`, and the REPL's optional final `;` | Built |
| Functions, then closures | Planned |
| Strings, arrays, hashes, builtins | Planned |
| Resolver | Planned |
| Bytecode compiler and VM | Planned |
| Own heap and garbage collector | Planned |

The tree-walking interpreter is complete when the fibonacci, counter and map/filter/reduce programs
above run. After that the language stops changing: the VM and the garbage collector change how
programs run, never what they mean.

## Open questions

Each one has a proposed answer, and the sections above use it. Change any of them, and update the
sections to match.

1. **File extension.** The language is named lavaCrypt. Its source files don't have an extension
   yet.
2. **What `&&` and `||` return.** Settled: always `true` or `false`. The alternative was to return
   whichever operand decided the result, which makes `name || "anonymous"` work.
3. **`let` twice in the same block.** Settled: a runtime error, in the REPL too (changed on
   2026-12-15; it used to replace the first). See [Statements and scope](#7-statements-and-scope).
   Catching it before the program runs needs the parser to track scopes. That is deferred to the
   bytecode compiler, which tracks scopes anyway.
4. **Arrays.** Proposed: they never change, and `push` returns a new array. The alternative is
   arrays that change, with `a[i] = x;` and a `push` that modifies the array in place.
5. **`==` on arrays and hashes.** Proposed: identity (the same object). The alternative is equal
   contents.
6. **Output.** Proposed: a `print` builtin, available once calls exist. The alternative is a `print`
   statement, available as soon as the interpreter runs.
7. **Parentheses around conditions.** Proposed: optional, as in Go. The alternative is to require
   them, as in C.
