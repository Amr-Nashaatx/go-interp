package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/eval"
	"github.com/Amr-Nashaatx/go-interp/parser"
	s "github.com/Amr-Nashaatx/go-interp/scanner"
)

func RunRepl(r io.Reader) {
	scanner := bufio.NewScanner(r)
	interp := eval.New()

	for fmt.Printf(">>"); scanner.Scan(); fmt.Printf(">>") {
		line := scanner.Text()

		prog, err := parser.New(s.New(line), parser.Pratt).Interactive().ParseProgram()
		if err != nil {
			fmt.Println(err)
			continue
		}

		v, err := interp.Run(prog)
		if err != nil {
			fmt.Println(err)
			continue
		}

		if len(prog.Statements) > 0 {
			lastStmt := prog.Statements[len(prog.Statements)-1]
			if _, ok := lastStmt.(*ast.ExpressionStatement); ok {
				fmt.Println(v)
			}
		}
	}
}
