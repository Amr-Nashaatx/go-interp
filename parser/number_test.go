package parser_test

import (
	"testing"

	"github.com/Amr-Nashaatx/go-interp/parser"
	"github.com/Amr-Nashaatx/go-interp/scanner"
)

// A number literal keeps every digit a float64 can hold.
func TestNumberLiteralPrecision(t *testing.T) {
	prog, err := parser.New(scanner.New("16777217;"), parser.Pratt).ParseProgram()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := prog.String(), "16777217;\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
