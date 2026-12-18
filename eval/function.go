package eval

import (
	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/token"
	"github.com/Amr-Nashaatx/go-interp/value"
)

type function struct {
	params []*token.Token
	body   *ast.Block
	env    *environment
}

func (f function) Type() value.Type {
	return value.FunctionType
}

func (f function) String() string {
	return "<fn>"
}
