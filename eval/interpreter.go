package eval

import (
	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/diag"
	"github.com/Amr-Nashaatx/go-interp/value"
)

type Interpreter struct {
	globals *environment
}

func New() *Interpreter {
	return &Interpreter{globals: newEnvironment(nil)}
}

func (interp *Interpreter) Run(prog *ast.Program) (v value.Value, e error) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if ee, ok := r.(*diag.Error); ok {
			v = value.Null // optional: make the value explicit on error
			e = ee
			return
		}
		panic(r)
	}()

	result := value.Null
	for _, stmt := range prog.Statements {
		// The parser rejects a return outside a function, so the signal is
		// always normal here.
		result, _ = exec(stmt, interp.globals)
	}

	return result, nil
}
