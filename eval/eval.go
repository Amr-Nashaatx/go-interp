package eval

import (
	"fmt"

	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/diag"
	"github.com/Amr-Nashaatx/go-interp/value"
)

func exec(s ast.Statement, env *environment) value.Value {
	switch stmt := s.(type) {
	case *ast.ForStatement:
		loopEnv := env.inner()
		if stmt.Init != nil {
			exec(stmt.Init, loopEnv)
		}
		for stmt.Cond == nil || value.Truthy(eval(stmt.Cond, loopEnv)) {
			exec(stmt.Body, loopEnv)
			if stmt.Update == nil {
				continue
			}
			exec(stmt.Update, loopEnv)
		}
		return value.Null
	case *ast.IfStatement:
		if value.Truthy(eval(stmt.Cond, env)) {
			exec(stmt.Then, env.inner())
		} else if stmt.ElseBranch != nil {
			exec(stmt.ElseBranch, env.inner())
		}
		return value.Null
	case *ast.WhileStatement:
		for value.Truthy(eval(stmt.Cond, env)) {
			exec(stmt.Body, env.inner())
		}
		return value.Null

	case *ast.LetStatement:
		val := eval(stmt.Value, env)
		env.define(stmt.Name, val)
		return value.Null
	case *ast.ExpressionStatement:
		return eval(stmt.Value, env)
	case *ast.AssignStatement:
		val := eval(stmt.Value, env)
		ok := env.assign(stmt.Target.Name, val)
		if !ok {
			panic(&diag.Error{Line: stmt.Anchor().Line, Col: stmt.Anchor().Col, Msg: fmt.Sprintf("undefined variable %v", stmt.Target.Name)})
		}
		return value.Null
	case *ast.Block:
		inner := env.inner()
		for _, innerStmt := range stmt.Statements {
			exec(innerStmt, inner)
		}
		return value.Null
	}
	panic(fmt.Sprintf("internal error: eval: unhandled %T", s))
}

func eval(e ast.Expression, env *environment) value.Value {
	switch e := e.(type) {
	case *ast.NumberLiteral:
		return value.WrapNum(e.Value)
	case *ast.NullLiteral:
		return value.Null
	case *ast.LogicalExpression:
		switch e.Operator {
		case "&&":
			l := eval(e.Left, env)
			if !value.Truthy(l) {
				return value.False
			}
			r := eval(e.Right, env)
			return value.WrapBool(value.Truthy(l) && value.Truthy(r))
		case "||":
			l := eval(e.Left, env)
			if value.Truthy(l) {
				return value.True
			}
			r := eval(e.Right, env)
			return value.WrapBool(value.Truthy(l) || value.Truthy(r))
		default:
			panic(formatErr(e, fmt.Sprintf("unexpected operator %v", e.Operator)))
		}
	case *ast.FunctionCall:
		return call(e, env)
	case *ast.BooleanLiteral:
		if e.Value {
			return value.True
		}
		return value.False

	case *ast.Identifier:
		v, ok := env.get(e.Name)
		if !ok {
			panic(formatErr(e, fmt.Sprintf("undefined variable %v", e.Name)))
		}
		return v
	case *ast.FunctionLiteral:
		return value.WrapObj(&function{params: e.Params, body: &e.Body, env: env})
	case *ast.PrefixExpression:
		r := eval(e.Right, env)
		v, err := prefix(e.Operator, r)
		if err != nil {
			panic(formatErr(e, err.Error()))
		}
		return v
	case *ast.InfixExpression:
		l := eval(e.Left, env)
		r := eval(e.Right, env)

		v, err := infix(e.Operator, l, r)
		if err != nil {
			panic(formatErr(e, err.Error()))
		}
		return v
	}
	panic(fmt.Sprintf("internal error: eval: unhandled expression %T", e))
}

func call(e ast.Expression, env *environment) value.Value {
	call, _ := e.(*ast.FunctionCall)
	f := eval(call.Callee, env)
	var args []value.Value
	for _, arg := range call.Args {
		args = append(args, eval(arg, env))
	}
	if f.Type() != value.FunctionType {
		panic(formatErr(e, fmt.Sprintf("expected a function, found %v", f.Type())))
	}
	funcObj := value.UnwrapObj(f).(*function)
	if len(call.Args) != len(funcObj.params) {
		plural := len(funcObj.params) > 1 || len(funcObj.params) == 0
		s := ""
		if plural {
			s = "s"
		}
		panic(formatErr(e, fmt.Sprintf("expected %v argument%v, found %v", len(funcObj.params), s, len(call.Args))))
	}
	callEnv := newEnvironment(funcObj.env)
	for i, param := range funcObj.params {
		callEnv.define(param.Lexeme, args[i])
	}
	for _, stmt := range funcObj.body.Statements {
		exec(stmt, callEnv)
	}
	return value.Null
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
