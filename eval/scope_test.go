package eval_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/eval"
)

// checkErrors runs each case on a fresh interpreter and compares the error text.
func checkErrors(t *testing.T, tests []valueCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := run(t, tt.src)
			if err == nil {
				t.Fatalf("%s: got no error, want %q", tt.src, tt.want)
			}
			if got := err.Error(); got != tt.want {
				t.Errorf("%s\ngot  %q\nwant %q", tt.src, got, tt.want)
			}
		})
	}
}

// let binds a name and assignment changes a binding. Both are statements, so
// neither gives the program a value.
func TestBindings(t *testing.T) {
	checkValues(t, []valueCase{
		{"let-read", "let x = 2; x * 3;", "6"},
		{"let-result", "let x = 1;", "null"},
		{"assign-changes", "let x = 1; x = x + 1; x;", "2"},
		{"assign-result", "let x = 1; x = 5;", "null"},
	})
}

// A block is a scope. A name is looked up from the innermost scope outward, let
// binds in the innermost scope, and assignment changes the nearest binding.
func TestScope(t *testing.T) {
	checkValues(t, []valueCase{
		{"outer-visible", "let x = 1; let r = 0; { r = x + 1; } r;", "2"},
		{"shadow-ends", "let x = 1; { let x = 2; } x;", "1"},
		{"assign-outer", "let x = 1; { x = 2; } x;", "2"},
		{"assign-shadow", "let x = 1; { let x = 2; x = 3; } x;", "1"},
		{"deep", "let a = 1; { { { a = a + 1; } } } a;", "2"},
		{"back-to-enclosing", "let r = 0; { let a = 1; { let b = 2; } r = a; } r;", "1"},
	})
}

// Reading or assigning a name with no binding in scope is a runtime error at the
// name. An assignment evaluates its value first.
func TestNameErrors(t *testing.T) {
	checkErrors(t, []valueCase{
		{"read", "x;", "1:1: undefined variable x"},
		{"operand", "true + y;", "1:8: undefined variable y"},
		{"assign", "y = 1;", "1:1: undefined variable y"},
		{"assign-value-first", "y = 1 + true;", "1:7: expected two numbers for +, found number and boolean"},
		{"out-of-scope", "{ let y = 1; } y;", "1:16: undefined variable y"},
		{"sibling", "{ let t = 1; } { t; }", "1:18: undefined variable t"},
	})
}

// One interpreter keeps its global scope from one Run to the next. Statements
// that ran before a runtime error keep their effects, and an error inside a
// block leaves the interpreter back in the global scope.
func TestPersistence(t *testing.T) {
	type step struct{ src, want string } // want is the value, or the error text

	tests := []struct {
		name  string
		steps []step
	}{
		{"globals-persist", []step{
			{"let a = 2;", "null"},
			{"a * 3;", "6"},
		}},
		{"effects-before-error", []step{
			{"let a = 1; let b = a + true;", "1:22: expected two numbers for +, found number and boolean"},
			{"a;", "1"},
			{"b;", "1:1: undefined variable b"},
		}},
		{"error-leaves-block", []step{
			{"let x = 1; { x = 2; let y = 3; y + true; }", "1:34: expected two numbers for +, found number and boolean"},
			{"x;", "2"},
			{"y;", "1:1: undefined variable y"},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := eval.New()
			for _, s := range tt.steps {
				got, err := runOn(t, in, s.src)
				if err != nil {
					got = err.Error()
				}
				if got != s.want {
					t.Fatalf("%s\ngot  %q\nwant %q", s.src, got, s.want)
				}
			}
		})
	}
}
