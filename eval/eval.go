package eval

import (
	"fmt"

	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/diag"
	"github.com/Amr-Nashaatx/go-interp/value"
)

func Run(prog *ast.Program) (v value.Value, e error) {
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
		result = exec(stmt)
	}

	return result, nil
}

func exec(s ast.Statement) value.Value {
	switch stmt := s.(type) {
	case *ast.ExpressionStatement:
		return eval(stmt.Value)
	case *ast.Block:
		for _, innerStmt := range stmt.Statements {
			exec(innerStmt)
		}
		return value.Null
	}
	panic(fmt.Sprintf("internal error: eval: unhandled %T", s))
}

func eval(e ast.Expression) value.Value {
	switch e := e.(type) {
	case *ast.NumberLiteral:
		return value.WrapNum(e.Value)
	case *ast.NullLiteral:
		return value.Null
	case *ast.BooleanLiteral:
		if e.Value {
			return value.True
		}
		return value.False

	case *ast.PrefixExpression:
		r := eval(e.Right)
		v, err := prefix(e.Operator, r)
		if err != nil {
			panic(formatErr(e, err.Error()))
		}
		return v
	case *ast.InfixExpression:
		l := eval(e.Left)
		r := eval(e.Right)

		v, err := infix(e.Operator, l, r)
		if err != nil {
			panic(formatErr(e, err.Error()))
		}
		return v
	}
	panic(fmt.Sprintf("internal error: eval: unhandled expression %T", e))
}

func formatErr(e ast.Expression, msg string) *diag.Error {
	return &diag.Error{Line: e.Anchor().Line, Col: e.Anchor().Col, Msg: msg}
}

func prefix(op string, v value.Value) (value.Value, error) {
	switch op {
	case "!":
		return value.WrapBool(!value.Truthy(v)), nil
	case "-":
		n, ok := value.UnwrapNum(v)
		if !ok {
			return value.Value{}, fmt.Errorf("expected a number for -, found %v", v.Type())
		}
		return value.WrapNum(-n), nil
	}

	panic(fmt.Sprintf("internal error: eval: unhandled prefix expression %v", op))
}

func infix(op string, left, right value.Value) (value.Value, error) {
	switch op {
	case "==":
		return value.WrapBool(value.Equal(left, right)), nil
	case "!=":
		return value.WrapBool(!value.Equal(left, right)), nil
	case "+", "-", "*", "/":
		x, okx := value.UnwrapNum(left)
		y, oky := value.UnwrapNum(right)

		if !okx || !oky {
			return value.Value{}, fmt.Errorf("expected two numbers for %v, found %v and %v", op, left.Type(), right.Type())
		}
		return value.WrapNum(arithmeticOp(op, x, y)), nil
	case "<", ">", "<=", ">=":
		x, okx := value.UnwrapNum(left)
		y, oky := value.UnwrapNum(right)

		if !okx || !oky {
			return value.Value{}, fmt.Errorf("expected two numbers for %v, found %v and %v", op, left.Type(), right.Type())
		}
		return value.WrapBool(comparisonOp(op, x, y)), nil

	}

	panic(fmt.Sprintf("internal error: eval: unhandled infix expression %v", op))
}

func arithmeticOp(op string, l, r float64) float64 {
	switch op {
	case "+":
		return l + r
	case "-":
		return l - r
	case "*":
		return l * r
	case "/":
		return l / r
	}
	panic(fmt.Sprintf("expected arithmetic operator, found %v", op))
}

func comparisonOp(op string, l, r float64) bool {
	switch op {
	case "<":
		return l < r
	case ">":
		return l > r
	case "<=":
		return l <= r
	case ">=":
		return l >= r
	}
	panic(fmt.Sprintf("expected comparison operator, found %v", op))
}
