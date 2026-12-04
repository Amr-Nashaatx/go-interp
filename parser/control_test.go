package parser_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// checkRenders parses each case with the Pratt strategy and compares the
// rendered program.
func checkRenders(t *testing.T, tests []struct{ name, src, want string }) {
	t.Helper()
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

// && binds tighter than ||, both are looser than ==, and both group to the
// left. Prefix operators still bind tightest.
func TestLogicalPrecedence(t *testing.T) {
	checkRenders(t, []struct{ name, src, want string }{
		{"and-over-or", "a || b && c;", "(a || (b && c));\n"},
		{"and-first", "a && b || c;", "((a && b) || c);\n"},
		{"equality-over-and", "a && b == c;", "(a && (b == c));\n"},
		{"or-left", "a || b || c;", "((a || b) || c);\n"},
		{"and-left", "a && b && c;", "((a && b) && c);\n"},
		{"prefix", "!a && b;", "((!a) && b);\n"},
	})
}

// if and while render as the keyword, the condition, then the block. An else
// if is an else followed by another if statement. No semicolon follows the
// closing brace.
func TestControlStatements(t *testing.T) {
	checkRenders(t, []struct{ name, src, want string }{
		{"if", "if x { y; }", "if x { y; }\n"},
		{"if-else", "if x < 1 { y = 1; } else { y = 2; }", "if (x < 1) { y = 1; } else { y = 2; }\n"},
		{"else-if", "if a { } else if b { } else { }", "if a { } else if b { } else { }\n"},
		{"parenthesised", "if (x) { }", "if x { }\n"},
		{"while", "while i < 3 { i = i + 1; }", "while (i < 3) { i = (i + 1); }\n"},
		{"in-block", "{ while a { if b { } } }", "{ while a { if b { } } }\n"},
		{"no-semicolon", "if a { } x;", "if a { }\nx;\n"},
	})
}

// if and while are anchored at their keyword.
func TestControlAnchors(t *testing.T) {
	prog, err := parser.New(scanner.New("if a { }\n  while b { }"), parser.Pratt).ParseProgram()
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(prog.Statements))
	}
	want := []struct {
		lexeme    string
		line, col int
	}{{"if", 1, 1}, {"while", 2, 3}}

	for i, w := range want {
		tok := prog.Statements[i].Anchor()
		if tok.Lexeme != w.lexeme || tok.Line != w.line || tok.Col != w.col {
			t.Errorf("statement %d: anchor %q at %d:%d, want %q at %d:%d",
				i, tok.Lexeme, tok.Line, tok.Col, w.lexeme, w.line, w.col)
		}
	}
}

// The body of if and while must be a block.
func TestControlErrors(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"if-body", "if true x;", `1:9: expected L_CURL_BRACE, found "x"`},
		{"while-body", "while x y;", `1:9: expected L_CURL_BRACE, found "y"`},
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

// After a syntax error, parsing resumes at the next if or while.
func TestControlRecovery(t *testing.T) {
	tests := []struct{ name, src, wantErr, wantProg string }{
		{"before-if", "let x 1 if y { z; }", `1:7: expected ASSIGN, found "1"`, "if y { z; }\n"},
		{"before-while", "let x 1 while y { z; }", `1:7: expected ASSIGN, found "1"`, "while y { z; }\n"},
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
}
