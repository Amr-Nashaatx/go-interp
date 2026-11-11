package eval_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/eval"
	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

type valueCase struct {
	name string
	src  string
	want string
}

// run parses src with the Pratt strategy and runs it on a fresh interpreter.
func run(t *testing.T, src string) (string, error) {
	t.Helper()
	return runOn(t, eval.New(), src)
}

// runOn parses src with the Pratt strategy and runs it on in. A panic fails the
// row instead of stopping the whole test binary.
func runOn(t *testing.T, in *eval.Interpreter, src string) (string, error) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("%s: panicked: %v", src, r)
		}
	}()
	prog, err := parser.New(scanner.New(src), parser.Pratt).ParseProgram()
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	v, err := in.Run(prog)
	return v.String(), err
}

// checkValues runs each case and compares the printed result.
func checkValues(t *testing.T, tests []valueCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := run(t, tt.src)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("%s got %s, want %s", tt.src, got, tt.want)
			}
		})
	}
}

// Literals evaluate to the values they spell.
func TestLiterals(t *testing.T) {
	checkValues(t, []valueCase{
		{"number", "2.5;", "2.5"},
		{"true", "true;", "true"},
		{"false", "false;", "false"},
		{"null", "null;", "null"},
	})
}

// Arithmetic follows the tree's shape and IEEE floats.
func TestArithmetic(t *testing.T) {
	checkValues(t, []valueCase{
		{"precedence", "1 + 2 * 3;", "7"},
		{"subtract", "10 - 4 - 3;", "3"},
		{"divide-by-zero", "1 / 0;", "+Inf"},
		{"negate", "-(2 - 5);", "3"},
	})
}

// Comparisons take two numbers and give a boolean.
func TestComparison(t *testing.T) {
	checkValues(t, []valueCase{
		{"less", "1 < 2;", "true"},
		{"greater", "1 > 2;", "false"},
		{"less-equal", "2 <= 2;", "true"},
		{"greater-equal", "2 >= 2;", "true"},
	})
}

// == and != take any two values and never convert.
func TestEquality(t *testing.T) {
	checkValues(t, []valueCase{
		{"computed", "2 == 1 + 1;", "true"},
		{"mixed-types", "1 == true;", "false"},
		{"not-equal", "null != false;", "true"},
		{"nan", "0 / 0 == 0 / 0;", "false"},
	})
}

// ! takes any value and gives the opposite of its truthiness.
func TestNot(t *testing.T) {
	checkValues(t, []valueCase{
		{"zero", "!0;", "false"},
		{"null", "!null;", "true"},
	})
}

// A program's result is its last statement's value if that statement is an
// expression statement, and null otherwise.
func TestProgramResult(t *testing.T) {
	checkValues(t, []valueCase{
		{"last", "1; 2;", "2"},
		{"block-last", "1; { 2; }", "null"},
		{"empty", "", "null"},
	})
}

// A runtime error points at the operator that refused its operands, and the
// first one stops the program.
func TestRuntimeErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"add-boolean", "1 + true;", "1:3: expected two numbers for +, found number and boolean"},
		{"negate-null", "-null;", "1:1: expected a number for -, found null"},
		{"chained-compare", "1 < 2 < 3;", "1:7: expected two numbers for <, found boolean and number"},
		{"left-first", "(1 + true) + (2 + false);", "1:4: expected two numbers for +, found number and boolean"},
		{"operands-first", "true + (1 + false);", "1:11: expected two numbers for +, found number and boolean"},
		{"in-block", "{ 1; { false - 1; } }", "1:14: expected two numbers for -, found boolean and number"},
		{"stops", "1;\nnull * 2;\n-true;", "2:6: expected two numbers for *, found null and number"},
	}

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
