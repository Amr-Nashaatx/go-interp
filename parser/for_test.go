package parser_test

import (
	"strings"
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// A for statement has three clauses separated by semicolons, and any of them
// may be empty. It renders as "for", each clause without its own semicolon,
// then the block.
func TestForStatements(t *testing.T) {
	checkRenders(t, []struct{ name, src, want string }{
		{"full", "for let i = 0; i < 3; i = i + 1 { x; }", "for let i = 0; (i < 3); i = (i + 1) { x; }\n"},
		{"assign-init", "for i = 0; i < 3; i = i + 1 { }", "for i = 0; (i < 3); i = (i + 1) { }\n"},
		{"expr-init", "for f; i < 3; i { }", "for f; (i < 3); i { }\n"},
		{"no-init", "for ; i < 3; i = i + 1 { }", "for ; (i < 3); i = (i + 1) { }\n"},
		{"no-update", "for let i = 0; i < 3; { }", "for let i = 0; (i < 3); { }\n"},
		{"all-empty", "for ;; { }", "for ;; { }\n"},
		{"parenthesised", "for ; (i); { }", "for ; i; { }\n"},
		{"no-semicolon", "for ;; { } x;", "for ;; { }\nx;\n"},
		{"in-block", "{ for ;; { for ;; { } } }", "{ for ;; { for ;; { } } }\n"},
	})
}

// A for statement is anchored at its keyword.
func TestForAnchor(t *testing.T) {
	prog, err := parser.New(scanner.New("x;\n  for ;; { }"), parser.Pratt).ParseProgram()
	if err != nil {
		t.Fatal(err)
	}
	if len(prog.Statements) != 2 {
		t.Fatalf("got %d statements, want 2", len(prog.Statements))
	}
	tok := prog.Statements[1].Anchor()
	if tok.Lexeme != "for" || tok.Line != 2 || tok.Col != 3 {
		t.Errorf("anchor %q at %d:%d, want \"for\" at 2:3", tok.Lexeme, tok.Line, tok.Col)
	}
}

// Both semicolons are required, the update has no semicolon of its own, and
// the body must be a block. Only the first error is checked.
func TestForErrors(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"first-semicolon", "for let i = 0 i < 3; { }", `1:15: expected SEMICOLON, found "i"`},
		{"second-semicolon", "for ; i < 3 { }", `1:13: expected SEMICOLON, found "{"`},
		{"update-semicolon", "for ;; i = i + 1; { }", `1:17: expected L_CURL_BRACE, found ";"`},
		{"body", "for ;; i = i + 1 x;", `1:18: expected L_CURL_BRACE, found "x"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.New(scanner.New(tt.src), parser.Pratt).ParseProgram()
			if err == nil {
				t.Fatalf("got no error, want %q", tt.want)
			}
			if got, _, _ := strings.Cut(err.Error(), "\n"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// After a syntax error, parsing resumes at the next for.
func TestForRecovery(t *testing.T) {
	prog, err := parser.New(scanner.New("let x 1 for ;; { }"), parser.Pratt).ParseProgram()
	want := `1:7: expected ASSIGN, found "1"`
	if err == nil {
		t.Fatalf("got no error, want %q", want)
	}
	if got := err.Error(); got != want {
		t.Errorf("got error %q, want %q", got, want)
	}
	if got := prog.String(); got != "for ;; { }\n" {
		t.Errorf("got program %q, want %q", got, "for ;; { }\n")
	}
}
