package parser

import (
	"fmt"
	"strconv"

	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/diag"
	"github.com/Amr-Nashaatx/go-interp/token"
)

type pratt struct{}

func (p *pratt) expression(pars *Parser) ast.Expression {
	return p.parseExpression(pars, 0)
}

func (p *pratt) parseExpression(pars *Parser, minBindPow int) ast.Expression {
	left := p.parsePrefix(pars)

	for {
		op := pars.peek()
		if !isInfixOp(op.Lexeme) {
			break
		}

		lbp, rbp := p.bindingPower(op.Lexeme)
		if lbp < minBindPow {
			break
		}
		pars.consume()
		right := p.parseExpression(pars, rbp)
		left = &ast.InfixExpression{Left: left, Right: right, Operator: op.Lexeme, Token: op}
	}

	return left
}

func (p *pratt) parsePrefix(pars *Parser) ast.Expression {
	if pars.check(token.NUMBER) {
		tok := pars.consume()
		n, _ := strconv.ParseFloat(tok.Lexeme, 64)
		return &ast.NumberLiteral{Token: tok, Value: n}

	} else if pars.check(token.NULL) {
		return &ast.NullLiteral{Token: pars.consume()}
	} else if pars.check(token.TRUE) || pars.check(token.FALSE) {
		tok := pars.consume()
		if tok.Lexeme == "true" {
			return &ast.BooleanLiteral{Token: tok, Value: true}
		}
		return &ast.BooleanLiteral{Token: tok, Value: false}
	} else if pars.check(token.IDENT) {
		tok := pars.consume()
		return &ast.Identifier{Token: tok, Name: tok.Lexeme}
	} else if pars.check(token.LEFT_PAREN) {
		pars.consume()
		exp := p.expression(pars)
		pars.require(token.RIGHT_PAREN)
		return exp
	} else if pars.check(token.NEGATE) || pars.check(token.MINUS) {
		tok := pars.consume()
		return &ast.PrefixExpression{Token: tok, Operator: tok.Lexeme, Right: p.parseExpression(pars, 9)}
	} else {
		panic(&diag.Error{Line: pars.next.Line, Col: pars.next.Col, Msg: "expected an expression, found " + describe(pars.next)})
	}

}

func isInfixOp(op string) bool {
	tok, ok := token.LookupSymbol(op)
	if !ok {
		return false
	}
	m := map[token.TokenType]bool{
		token.GREATER: true,
		token.LESS:    true,
		token.GTE:     true,
		token.LTE:     true,
		token.MINUS:   true,
		token.MULTIP:  true,
		token.PLUS:    true,
		token.DIV:     true,
		token.EQUAL:   true,
		token.NOT_EQ:  true,
	}

	if _, ok := m[tok]; ok {
		return true
	}
	return false
}

func (p *pratt) bindingPower(opType string) (int, int) {
	op, ok := token.LookupSymbol(opType)
	if !ok {
		panic(fmt.Sprintf("expected an operator, found: %v", op))
	}
	switch op {
	case token.EQUAL, token.NOT_EQ:
		return 1, 2
	case token.GREATER, token.LESS, token.LTE, token.GTE:
		return 3, 4
	case token.PLUS, token.MINUS:
		return 5, 6
	case token.MULTIP, token.DIV:
		return 7, 8
	default:
		panic(fmt.Sprintf("cannot parse operator %v", op))
	}
}
