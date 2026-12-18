package parser_test

import (
	"strings"
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// A function literal renders as fn, its parameters, then its body.
func TestFunctionLiterals(t *testing.T) {
	checkRenders(t, []struct{ name, src, want string }{
		{"no-params", "let f = fn() { };", "let f = fn() { };\n"},
		{"params", "let f = fn(a, b) { return a + b; };", "let f = fn(a, b) { return (a + b); };\n"},
		{"nested", "let f = fn() { return fn(x) { return x; }; };", "let f = fn() { return fn(x) { return x; }; };\n"},
	})
}

// A call renders as the callee followed by its arguments in parentheses. It
// binds tighter than any prefix or infix operator, and calls chain to the left.
func TestCalls(t *testing.T) {
	checkRenders(t, []struct{ name, src, want string }{
		{"no-args", "f();", "f();\n"},
		{"args", "f(1, 2 + 3);", "f(1, (2 + 3));\n"},
		{"nested", "f(g(x), y);", "f(g(x), y);\n"},
		{"chained", "f(1)(2);", "f(1)(2);\n"},
		{"over-prefix", "-f(x);", "(-f(x));\n"},
		{"over-infix", "a + f(b) * c;", "(a + (f(b) * c));\n"},
		{"grouped-callee", "(f)(x);", "f(x);\n"},
		{"immediate", "(fn(x) { return x; })(1);", "fn(x) { return x; }(1);\n"},
		{"assigned", "x = f(1);", "x = f(1);\n"},
	})
}

// Malformed parameter and argument lists. Only the first error is checked.
func TestFunctionErrors(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"no-paren", "let f = fn a() { };", `1:12: expected LEFT_PAREN, found "a"`},
		{"param-not-name", "let f = fn(1) { };", `1:12: expected IDENT, found "1"`},
		{"param-no-comma", "let f = fn(a b) { };", `1:14: expected RIGHT_PAREN, found "b"`},
		{"param-trailing-comma", "let f = fn(a,) { };", `1:14: expected IDENT, found ")"`},
		{"param-duplicate", "let f = fn(a, b, a) { };", "1:18: duplicate parameter a"},
		{"body-not-block", "let f = fn() 1;", `1:14: expected L_CURL_BRACE, found "1"`},
		{"call-unclosed", "f(1, 2;", `1:7: expected RIGHT_PAREN, found ";"`},
		{"arg-trailing-comma", "f(1,);", `1:5: expected an expression, found ")"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.New(scanner.New(tt.src), parser.Pratt).ParseProgram()
			if err == nil {
				t.Fatalf("got no error, want %q", tt.want)
			}
			if got := strings.Split(err.Error(), "\n")[0]; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// return is only allowed inside a function body, at any depth of blocks and
// loops. Anywhere else it is a syntax error at the return keyword.
func TestReturnPlacement(t *testing.T) {
	t.Run("allowed", func(t *testing.T) {
		checkRenders(t, []struct{ name, src, want string }{
			{"in-loop", "let f = fn() { while true { return 1; } };", "let f = fn() { while true { return 1; } };\n"},
			{"nested", "let f = fn() { let g = fn() { return 1; }; return g; };", "let f = fn() { let g = fn() { return 1; }; return g; };\n"},
			{"declaration", "fn f() { return 1; }", "let f = fn() { return 1; };\n"},
		})
	})

	tests := []struct{ name, src, wantErr, wantProg string }{
		{"top-level", "return 1; x;", "1:1: return outside a function", "x;\n"},
		{"in-block", "{ return 1; }", "1:3: return outside a function", "{ }\n"},
		{"in-loop", "while true { return 1; }", "1:14: return outside a function", "while true { }\n"},
		{"after-function", "let f = fn() { return 1; }; return 2;", "1:29: return outside a function", "let f = fn() { return 1; };\n"},
		{"after-declaration", "fn f() { return 1; } return 2;", "1:22: return outside a function", "let f = fn() { return 1; };\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, err := parser.New(scanner.New(tt.src), parser.Pratt).ParseProgram()
			if err == nil {
				t.Fatalf("got no error, want %q", tt.wantErr)
			}
			if got := err.Error(); got != tt.wantErr {
				t.Errorf("got error %q, want %q", got, tt.wantErr)
			}
			if got := prog.String(); got != tt.wantProg {
				t.Errorf("got program %q, want %q", got, tt.wantProg)
			}
		})
	}

	// A syntax error inside a function literal must not leave the parser
	// thinking it is still inside a function. Only the last error is checked.
	t.Run("after-bad-params", func(t *testing.T) {
		src := "let f = fn(a b) { }; return 1;"
		want := "1:22: return outside a function"
		_, err := parser.New(scanner.New(src), parser.Pratt).ParseProgram()
		if err == nil {
			t.Fatalf("got no error, want %q last", want)
		}
		lines := strings.Split(err.Error(), "\n")
		if got := lines[len(lines)-1]; got != want {
			t.Errorf("got last error %q, want %q", got, want)
		}
	})
}

// fn name(params) { body } at the start of a statement declares a function. It
// means let name = fn(params) { body }; and renders as that. No ";" follows.
func TestFunctionDeclarations(t *testing.T) {
	checkRenders(t, []struct{ name, src, want string }{
		{"no-params", "fn f() { }", "let f = fn() { };\n"},
		{"params", "fn add(a, b) { return a + b; }", "let add = fn(a, b) { return (a + b); };\n"},
		{"no-semicolon", "fn f() { } f();", "let f = fn() { };\nf();\n"},
		{"in-block", "{ fn g() { } }", "{ let g = fn() { }; }\n"},
		{"grouped-literal", "(fn() { })();", "fn() { }();\n"},
	})
}

// At the start of a statement, fn always begins a declaration, so a name must
// follow it. Only the first error is checked.
func TestFunctionDeclarationErrors(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"literal-at-start", "fn() { }();", `1:3: expected IDENT, found "("`},
		{"name-not-ident", "fn 1() { }", `1:4: expected IDENT, found "1"`},
		{"no-params", "fn f { }", `1:6: expected LEFT_PAREN, found "{"`},
		{"param-duplicate", "fn f(x, x) { }", "1:9: duplicate parameter x"},
		{"semicolon-after", "fn f() { };", `1:11: expected an expression, found ";"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.New(scanner.New(tt.src), parser.Pratt).ParseProgram()
			if err == nil {
				t.Fatalf("got no error, want %q", tt.want)
			}
			if got := strings.Split(err.Error(), "\n")[0]; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// After a syntax error, recovery stops before fn, so a declaration on the next
// line is parsed whole. If recovery skipped into its body, the return there
// would be reported as outside a function. All errors are checked.
func TestDeclarationRecovery(t *testing.T) {
	src := "let x = 1 + * 2\nfn f() { return 1; }\nreturn 2;"
	want := "1:13: expected an expression, found \"*\"\n3:1: return outside a function"
	_, err := parser.New(scanner.New(src), parser.Pratt).ParseProgram()
	if err == nil {
		t.Fatalf("got no error, want %q", want)
	}
	if got := err.Error(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
