package eval_test

import (
	"testing"
	"time"

	"github.com/Amr-Nashaatx/go-interp/eval"
	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// && and || on operands whose truthiness decides the result. Every expected
// value here is the same whether && and || give a boolean or the operand that
// decided.
func TestLogical(t *testing.T) {
	checkValues(t, []valueCase{
		{"and", "true && true;", "true"},
		{"and-left-false", "false && true;", "false"},
		{"and-right-false", "true && false;", "false"},
		{"or", "false || true;", "true"},
		{"or-both-false", "false || false;", "false"},
		{"or-left-true", "true || false;", "true"},
		{"zero-truthy", "0 && true;", "true"},
		{"null-falsy", "null || true;", "true"},
	})
}

// && and || always give a boolean, never the operand that decided (spec open
// question 2). Under the other answer these would be 2, null, 5 and 0.
func TestLogicalGivesBoolean(t *testing.T) {
	checkValues(t, []valueCase{
		{"and-right", "1 && 2;", "true"},
		{"and-left", "null && 1;", "false"},
		{"or-left", "5 || false;", "true"},
		{"or-right", "false || 0;", "true"},
	})
}

// The left operand always runs first. The right operand runs only when the left
// one doesn't decide the result.
func TestShortCircuit(t *testing.T) {
	checkValues(t, []valueCase{
		{"and-skips", "false && nope;", "false"},
		{"or-skips", "true || (1 + true);", "true"},
	})
	checkErrors(t, []valueCase{
		{"and-runs-right", "true && nope;", "1:9: undefined variable nope"},
		{"or-runs-right", "false || (1 + true);", "1:13: expected two numbers for +, found number and boolean"},
		{"left-first", "nope && (1 + true);", "1:1: undefined variable nope"},
	})
}

// if runs one branch or none. Each branch is a block, and the statement has no
// value.
func TestIf(t *testing.T) {
	checkValues(t, []valueCase{
		{"then", "let x = 0; if true { x = 1; } else { x = 2; } x;", "1"},
		{"else", "let x = 0; if false { x = 1; } else { x = 2; } x;", "2"},
		{"no-else", "let x = 0; if false { x = 1; } x;", "0"},
		{"else-if", "let x = 0; if false { x = 1; } else if true { x = 2; } else { x = 3; } x;", "2"},
		{"zero-truthy", "let x = 0; if 0 { x = 1; } x;", "1"},
		{"null-falsy", "let x = 0; if null { x = 1; } x;", "0"},
		{"own-scope", "let x = 1; if true { let x = 2; } x;", "1"},
		{"no-value", "if true { 1; }", "null"},
	})
}

// while runs its block again for as long as the condition is truthy, in a new
// scope each time round. Each row fails if it runs for more than two seconds.
func TestWhile(t *testing.T) {
	tests := []valueCase{
		{"never", "let x = 0; while false { x = 1; } x;", "0"},
		{"sum", "let i = 0; let s = 0; while i < 5 { s = s + i; i = i + 1; } s;", "10"},
		{"fresh-scope", "let x = 0; let i = 0; while i < 2 { x = x + 1; let x = 10; i = i + 1; } x;", "2"},
		{"fib", "let a = 0; let b = 1; let n = 0; while n < 30 { let t = a + b; a = b; b = t; n = n + 1; } a;", "832040"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := runWithin(t, tt.src, 2*time.Second)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("%s got %s, want %s", tt.src, got, tt.want)
			}
		})
	}
}

// runWithin parses src with the Pratt strategy and runs it on a fresh
// interpreter in its own goroutine. The row fails if the run panics, or if it
// hasn't finished after d.
func runWithin(t *testing.T, src string, d time.Duration) (string, error) {
	t.Helper()
	type result struct {
		got      string
		err      error
		parseErr error
		panicked any
	}
	done := make(chan result, 1)

	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- result{panicked: r}
			}
		}()
		prog, err := parser.New(scanner.New(src), parser.Pratt).ParseProgram()
		if err != nil {
			done <- result{parseErr: err}
			return
		}
		v, err := eval.New().Run(prog)
		done <- result{got: v.String(), err: err}
	}()

	select {
	case r := <-done:
		if r.panicked != nil {
			t.Fatalf("%s: panicked: %v", src, r.panicked)
		}
		if r.parseErr != nil {
			t.Fatalf("parse error: %v", r.parseErr)
		}
		return r.got, r.err
	case <-time.After(d):
		t.Fatalf("%s: still running after %v", src, d)
	}
	return "", nil
}
