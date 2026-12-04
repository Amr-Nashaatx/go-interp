package repl_test

import (
	"strings"
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// In interactive mode, an expression statement at the very end of the input
// may leave out its semicolon. It renders with one, like any other.
func TestInteractiveRenders(t *testing.T) {
	tests := []struct{ name, src, want string }{
		{"bare", "1 + 2", "(1 + 2);\n"},
		{"after-let", "let x = 1; x", "let x = 1;\nx;\n"},
		{"after-block", "if a { } b", "if a { }\nb;\n"},
		{"with-semicolon", "1;", "1;\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prog, err := parser.New(scanner.New(tt.src), parser.Pratt).Interactive().ParseProgram()
			if err != nil {
				t.Fatal(err)
			}
			if got := prog.String(); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// Only a bare expression, and only at the end of the input, may leave out its
// semicolon. Without interactive mode nothing changes. Only the first error is
// checked.
func TestInteractiveErrors(t *testing.T) {
	tests := []struct {
		name, src   string
		interactive bool
		want        string
	}{
		{"assign", "x = 1", true, "1:6: expected SEMICOLON, found end of input"},
		{"let", "let x = 1", true, "1:10: expected SEMICOLON, found end of input"},
		{"return", "return x", true, "1:9: expected SEMICOLON, found end of input"},
		{"not-last", "1 2", true, `1:3: expected SEMICOLON, found "2"`},
		{"in-block", "{ x }", true, `1:5: expected SEMICOLON, found "}"`},
		{"file-mode", "1 + 2", false, "1:6: expected SEMICOLON, found end of input"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := parser.New(scanner.New(tt.src), parser.Pratt)
			if tt.interactive {
				p = p.Interactive()
			}
			_, err := p.ParseProgram()
			if err == nil {
				t.Fatalf("got no error, want %q", tt.want)
			}
			if got, _, _ := strings.Cut(err.Error(), "\n"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
