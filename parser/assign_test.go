package parser_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// Assignment parses as a statement and renders as name = value;. Parentheses
// around the name leave no trace. Checked under Pratt only.
func TestAssignment(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"simple", "x = 1 + 2;", "x = (1 + 2);\n"},
		{"in-block", "{ x = y; }", "{ x = y; }\n"},
		{"equality", "x == 1;", "(x == 1);\n"},
		{"name-alone", "x;", "x;\n"},
		{"parenthesised", "(x) = 1;", "x = 1;\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, err := parser.New(scanner.New(tt.src), parser.Pratt).ParseProgram()
			if err != nil {
				t.Fatal(err)
			}
			if got := prog.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// An assignment is anchored at its name.
func TestAssignmentAnchor(t *testing.T) {
	prog, err := parser.New(scanner.New("let a = 1;\n  a = 2;"), parser.Pratt).ParseProgram()
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(prog.Statements))
	}
	tok := prog.Statements[1].Anchor()
	if tok.Lexeme != "a" || tok.Line != 2 || tok.Col != 3 {
		t.Errorf("anchor %q at %d:%d, want \"a\" at 2:3", tok.Lexeme, tok.Line, tok.Col)
	}
}

// Assignment is not an expression, so it can't be chained or left without a
// value. Only a name can be assigned to: anything else is reported at the =,
// written the way the parser read it.
func TestAssignmentErrors(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"chained", "a = b = 1;", `1:7: expected SEMICOLON, found "="`},
		{"no-value", "x = ;", `1:5: expected an expression, found ";"`},
		{"number-target", "1 = 2;", `1:3: cannot assign to 1`},
		{"expression-target", "x + 1 = 2;", `1:7: cannot assign to (x + 1)`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, err := parser.New(scanner.New(tt.src), parser.Pratt).ParseProgram()
			if err == nil {
				t.Fatalf("got no error, want %q", tt.want)
			}
			if got := err.Error(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if got := prog.String(); got != "" {
				t.Errorf("got program %q, want it empty", got)
			}
		})
	}
}
