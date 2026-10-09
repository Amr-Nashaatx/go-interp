package parser_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// Both strategies must build the same tree from the same source.
var strategies = map[string]parser.Strategy{
	"descent": parser.Descent,
	"pratt":   parser.Pratt,
}

func TestParseProgram(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"let x = 1 + 2;", "let x = (1 + 2);\n"},
		{"return x;", "return x;\n"},
		{"x; { let y = x; { y; } }", "x;\n{ let y = x; { y; } }\n"},
		{"{ }", "{ }\n"},
		{"", ""},
		{"1 + 2 * 3;", "(1 + (2 * 3));\n"},
		{"1 * 2 + 3;", "((1 * 2) + 3);\n"},
		{"a - b - c;", "((a - b) - c);\n"},
		{"(1 + 2) * 3;", "((1 + 2) * 3);\n"},
		{"-a * b;", "((-a) * b);\n"},
		{"a + b == c < d;", "((a + b) == (c < d));\n"},
	}

	for name, s := range strategies {
		for _, tt := range tests {
			t.Run(name+"/"+tt.src, func(t *testing.T) {
				prog, _ := parser.New(scanner.New(tt.src), s).ParseProgram()
				got := prog.String()
				if got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			})
		}
	}
}

// Each statement is anchored at the token that selected its rule.
func TestStatementAnchors(t *testing.T) {
	prog, _ := parser.New(scanner.New("let a = 1; b + 2; { c; }"), parser.Pratt).ParseProgram()
	want := []string{"let", "b", "{"}

	for i, s := range prog.Statements {
		if got := s.Anchor().Lexeme; got != want[i] {
			t.Errorf("statement %d: anchor %q, want %q", i, got, want[i])
		}
	}
}

// Errors are reported with positions and recovery keeps the good statements.
// Checked under the Pratt strategy only.
func TestParseProgramError(t *testing.T) {
	tests := []struct {
		src      string
		wantErr  string
		wantProg string
	}{
		{src: "let x = 1;", wantErr: "", wantProg: "let x = 1;\n"},
		{src: "let x = 1 + ;\n{ let = 2; x; }\nreturn x;",
			wantErr:  "1:13: expected an expression, found \";\"\n2:7: expected IDENT, found \"=\"",
			wantProg: "{ x; }\nreturn x;\n"},
		{src: "let x 1;", wantErr: "1:7: expected ASSIGN, found \"1\"", wantProg: ""},
		{src: "x", wantErr: "1:2: expected SEMICOLON, found end of input", wantProg: ""},
		{src: "1 2;", wantErr: "1:3: expected SEMICOLON, found \"2\"", wantProg: ""},
		{src: "(1 + 2;", wantErr: "1:7: expected RIGHT_PAREN, found \";\"", wantProg: ""},
		{src: "* 3;", wantErr: "1:1: expected an expression, found \"*\"", wantProg: ""},
		{src: "{ let x = 1 }",
			wantErr:  "1:13: expected SEMICOLON, found \"}\"\n1:14: expected R_CURL_BRACE, found end of input",
			wantProg: ""},
		{src: "x; } let y = 1;", wantErr: "1:4: expected an expression, found \"}\"", wantProg: "x;\nlet y = 1;\n"},
		{src: "let = 1 } let y = 2;",
			wantErr:  "1:5: expected IDENT, found \"=\"\n1:9: expected an expression, found \"}\"",
			wantProg: "let y = 2;\n"},
	}

	for _, test := range tests {
		t.Run(test.src, func(t *testing.T) {
			prs := parser.New(scanner.New(test.src), parser.Pratt)
			prog, err := prs.ParseProgram()
			progStr := prog.String()

			expectedErrs := test.wantErr != ""

			if expectedErrs {
				if err == nil {
					t.Fatalf("expected errors, got none")
				}

				errStr := err.Error()
				if err.Error() != test.wantErr {
					t.Errorf("got error %q \n expected error %q \n", errStr, test.wantErr)
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error %q", err)
				}
			}
			if progStr != test.wantProg {
				t.Errorf("got %q, expected %q", progStr, test.wantProg)
			}
		})
	}
}
