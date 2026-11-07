package parser_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// true, false and null parse as expressions. Checked under Pratt only.
func TestKeywordLiterals(t *testing.T) {
	tests := []struct {
		src  string
		want string
	}{
		{"true;", "true;\n"},
		{"!false == null;", "((!false) == null);\n"},
		{"let x = -true;", "let x = (-true);\n"},
	}

	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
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
