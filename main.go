package main

import (
	"os"

	"github.com/Amr-Nashaatx/go-interp/repl"
)

func main() {
	repl.RunRepl(os.Stdin)
}
