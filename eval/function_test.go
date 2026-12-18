package eval_test

import (
	"testing"
	"time"

	"github.com/Amr-Nashaatx/go-interp/eval"
)

// checkWithin runs each case on a fresh interpreter with a two-second limit
// and compares the printed result, or the error when wantErr is set.
func checkWithin(t *testing.T, tests []valueCase, wantErr bool) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runWithin(t, tt.src, 2*time.Second)
			if wantErr {
				if err == nil {
					t.Fatalf("%s: got no error, want %q", tt.src, tt.want)
				}
				got = err.Error()
			} else if err != nil {
				t.Fatalf("%s: unexpected error: %v", tt.src, err)
			}
			if got != tt.want {
				t.Errorf("%s\ngot  %s\nwant %s", tt.src, got, tt.want)
			}
		})
	}
}

// A call binds each parameter to its argument and runs the body. It gives
// what return gives, or null if the body ends without a return.
func TestCall(t *testing.T) {
	checkWithin(t, []valueCase{
		{"identity", "let id = fn(x) { return x; }; id(5);", "5"},
		{"param-order", "let sub = fn(a, b) { return a - b; }; sub(10, 3);", "7"},
		{"no-params", "let f = fn() { return 42; }; f();", "42"},
		{"no-return", "let f = fn() { 1; }; f();", "null"},
		{"immediate", "(fn(x) { return x * 2; })(21);", "42"},
		{"chained", "let two = fn() { return 2; }; let get = fn() { return two; }; get()();", "2"},
		{"param-assign", "let f = fn(a) { a = a + 1; return a; }; f(1);", "2"},
		{"by-value", "let x = 1; let f = fn(a) { a = 5; return a; }; f(x); x;", "1"},
		{"fact", "let fact = fn(n) { if n < 2 { return 1; } return n * fact(n - 1); }; fact(10);", "3628800"},
		{"fib", "let fib = fn(n) { if n < 2 { return n; } return fib(n - 1) + fib(n - 2); }; fib(20);", "6765"},
	}, false)
}

// return ends the whole call at once, from any depth of blocks and loops, and
// only the call it is in.
func TestReturn(t *testing.T) {
	checkWithin(t, []valueCase{
		{"early", "let f = fn(n) { if n > 0 { return 1; } return 2; }; f(5);", "1"},
		{"skips-rest", "let x = 0; let f = fn() { return 1; x = 1; }; f(); x;", "0"},
		{"from-while", "let f = fn() { let i = 0; while true { i = i + 1; if i == 3 { return i; } } }; f();", "3"},
		{"from-for", "let f = fn() { for let i = 0; ; i = i + 1 { if i == 4 { return i; } } }; f();", "4"},
		{"loop-stops", "let n = 0; let f = fn() { while true { n = n + 1; return n; } }; f(); f();", "2"},
		{"inner-only", "let outer = fn() { let inner = fn() { return 1; }; inner(); return 2; }; outer();", "2"},
		{"caller-env", "let x = 1; let f = fn() { { let x = 2; return x; } }; f(); x;", "1"},
	}, false)
}

// A call's environment encloses the environment the function was created in,
// not the caller's. Parameters and body variables live only in the call.
func TestCallScope(t *testing.T) {
	checkWithin(t, []valueCase{
		{"lexical", "let x = 1; let f = fn() { return x; }; let g = fn() { let x = 2; return f(); }; g();", "1"},
		{"param-shadows", "let a = 1; let f = fn(a) { return a; }; f(2); a;", "1"},
		{"later-global", "let f = fn() { return later; }; let later = 3; f();", "3"},
	}, false)
	checkWithin(t, []valueCase{
		{"body-local", "let f = fn() { let t = 1; return t; }; f(); t;", "1:45: undefined variable t"},
	}, true)
}

// The callee is evaluated first, then the arguments from left to right, and
// only then is anything checked.
func TestCallOrder(t *testing.T) {
	checkWithin(t, []valueCase{
		{"args-left-to-right", "let n = 0; let tick = fn() { n = n + 1; return n; }; let sub = fn(a, b) { return a - b; }; sub(tick(), tick());", "-1"},
		{"callee-first", "let n = 1; let id = fn(x) { return x; }; let getf = fn() { n = n * 10; return id; }; let inc = fn() { n = n + 1; return n; }; getf()(inc());", "11"},
	}, false)
	checkWithin(t, []valueCase{
		{"args-before-callable", "1(nope);", "1:3: undefined variable nope"},
		{"args-before-arity", "let f = fn(a) { return a; }; f(nope, 2);", "1:32: undefined variable nope"},
	}, true)
}

// Calling something that isn't a function, or with the wrong number of
// arguments, is a runtime error at the call's opening parenthesis. An error
// inside the body keeps its own position.
func TestCallErrors(t *testing.T) {
	checkWithin(t, []valueCase{
		{"not-function", "let x = 1; x(2);", "1:13: expected a function, found number"},
		{"null", "null();", "1:5: expected a function, found null"},
		{"too-many", "let f = fn(a) { return a; }; f(1, 2);", "1:31: expected 1 argument, found 2"},
		{"too-few", "let f = fn(a, b) { return a; }; f(1);", "1:34: expected 2 arguments, found 1"},
		{"none-wanted", "let f = fn() { }; f(1);", "1:20: expected 0 arguments, found 1"},
		{"inside", "let f = fn() { return 1 + true; }; f();", "1:25: expected two numbers for +, found number and boolean"},
	}, true)
}

// A function is a value. It prints as <fn>, its type is function, it is
// truthy, and two functions are equal only if they are the same function.
func TestFunctionValues(t *testing.T) {
	checkWithin(t, []valueCase{
		{"prints", "let f = fn() { }; f;", "<fn>"},
		{"same", "let f = fn() { }; f == f;", "true"},
		{"copied", "let f = fn() { }; let g = f; f == g;", "true"},
		{"different", "(fn() { }) == fn() { };", "false"},
		{"not-number", "(fn() { }) == 1;", "false"},
		{"truthy", "let f = fn() { }; !f;", "false"},
	}, false)
	checkWithin(t, []valueCase{
		{"type-name", "let f = fn() { }; f + 1;", "1:21: expected two numbers for +, found function and number"},
	}, true)
}

// A declaration binds its name like let. The name exists from that statement
// on, in the block it is written in.
func TestFunctionDeclarations(t *testing.T) {
	checkWithin(t, []valueCase{
		{"declares", "fn f() { return 1; } f();", "1"},
		{"recursion", "fn fib(n) { if n < 2 { return n; } return fib(n - 1) + fib(n - 2); } fib(15);", "610"},
		{"prints", "fn f() { } f;", "<fn>"},
		{"grouped-literal", "(fn() { return 3; })();", "3"},
	}, false)
	checkWithin(t, []valueCase{
		{"block-local", "{ fn g() { } } g;", "1:16: undefined variable g"},
		{"not-hoisted", "f(); fn f() { }", "1:1: undefined variable f"},
	}, true)
}

// Declaring a name that the same scope already has is a runtime error at the
// start of the statement, after its value is evaluated. A function's parameters
// and the top level of its body share one scope. Inner blocks may still shadow.
func TestRedeclaration(t *testing.T) {
	checkWithin(t, []valueCase{
		{"let-let", "let a = 1; let a = 2;", "1:12: a is already defined in this scope"},
		{"fn-fn", "fn f() { } fn f() { }", "1:12: f is already defined in this scope"},
		{"let-fn", "let f = 1; fn f() { }", "1:12: f is already defined in this scope"},
		{"fn-let", "fn f() { } let f = 1;", "1:12: f is already defined in this scope"},
		{"in-block", "{ let a = 1; let a = 2; }", "1:14: a is already defined in this scope"},
		{"in-body", "fn f() { let x = 1; let x = 2; } f();", "1:21: x is already defined in this scope"},
		{"param-let", "fn f(a) { let a = 2; } f(1);", "1:11: a is already defined in this scope"},
		{"value-first", "let a = 1; let a = nope;", "1:20: undefined variable nope"},
	}, true)
	checkWithin(t, []valueCase{
		{"param-inner-block", "fn f(a) { { let a = 2; } return a; } f(1);", "1"},
		{"loop-body", "let i = 0; while i < 3 { let t = i; i = i + 1; } i;", "3"},
		{"for-body", "let n = 0; for let i = 0; i < 2; i = i + 1 { let i = 5; n = n + i; } n;", "10"},
		{"each-call", "fn f() { let x = 1; return x; } f(); f();", "1"},
	}, false)
}

// The REPL gets no exception: one interpreter keeps its globals between runs,
// so a later let of the same name fails. A let whose value failed never
// created its name.
func TestRedeclarationAcrossRuns(t *testing.T) {
	type step struct{ src, want string } // want is the value, or the error text

	tests := []struct {
		name  string
		steps []step
	}{
		{"let-again", []step{
			{"let a = 1;", "null"},
			{"let a = 2;", "1:1: a is already defined in this scope"},
			{"a = 2;", "null"},
			{"a;", "2"},
		}},
		{"fn-again", []step{
			{"fn f() { }", "null"},
			{"fn f() { }", "1:1: f is already defined in this scope"},
		}},
		{"failed-let", []step{
			{"let b = 1 + true;", "1:11: expected two numbers for +, found number and boolean"},
			{"let b = 1;", "null"},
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
