package ast

import (
	"github.com/Amr-Nashaatx/go-interp/token"
	"strconv"
	"strings"
)

type Identifier struct {
	Token *token.Token
	Name  string
}

func (id *Identifier) expressionNode() {}

func (id *Identifier) Anchor() *token.Token {
	return id.Token
}
func (id *Identifier) String() string {
	return id.Name
}

// ----------------------------
type NumberLiteral struct {
	Token *token.Token
	Value float64
}

func (nl *NumberLiteral) expressionNode() {}

func (nl *NumberLiteral) Anchor() *token.Token {
	return nl.Token
}
func (nl *NumberLiteral) String() string {
	return strconv.FormatFloat(nl.Value, 'f', -1, 64)
}

// ----------------------------
type NullLiteral struct {
	Token *token.Token
}

func (null *NullLiteral) expressionNode() {}

func (null *NullLiteral) Anchor() *token.Token {
	return null.Token
}
func (null *NullLiteral) String() string {
	return "null"
}

// ----------------------------
type BooleanLiteral struct {
	Token *token.Token
	Value bool
}

func (b *BooleanLiteral) expressionNode() {}

func (b *BooleanLiteral) Anchor() *token.Token {
	return b.Token
}
func (b *BooleanLiteral) String() string {
	if b.Value {
		return "true"
	}
	return "false"
}

// ----------------------------
type PrefixExpression struct {
	Token    *token.Token
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode() {}

func (pf *PrefixExpression) Anchor() *token.Token {
	return pf.Token
}
func (pf *PrefixExpression) String() string {
	var builder strings.Builder

	builder.WriteString("(")
	builder.WriteString(pf.Operator)
	builder.WriteString(pf.Right.String())
	builder.WriteString(")")

	return builder.String()
}

// ----------------------------
type InfixExpression struct {
	Token    *token.Token
	Left     Expression
	Operator string
	Right    Expression
}

func (ie *InfixExpression) expressionNode() {}

func (ie *InfixExpression) Anchor() *token.Token {
	return ie.Token
}
func (ie *InfixExpression) String() string {
	var builder strings.Builder

	builder.WriteString("(")
	builder.WriteString(ie.Left.String())
	builder.WriteString(" " + ie.Operator + " ")
	builder.WriteString(ie.Right.String())
	builder.WriteString(")")

	return builder.String()
}

// ----------------------------------
type LogicalExpression struct {
	Token    *token.Token
	Operator string
	Left     Expression
	Right    Expression
}

func (le *LogicalExpression) expressionNode() {}

func (le *LogicalExpression) Anchor() *token.Token {
	return le.Token
}
func (le *LogicalExpression) String() string {
	var builder strings.Builder

	builder.WriteString("(")
	builder.WriteString(le.Left.String())
	builder.WriteString(" " + le.Operator + " ")
	builder.WriteString(le.Right.String())
	builder.WriteString(")")

	return builder.String()
}

// ----------------------------------
type FunctionLiteral struct {
	Token  *token.Token
	Params []*token.Token
	Body   Block
}

func (fl *FunctionLiteral) expressionNode() {}
func (fl *FunctionLiteral) Anchor() *token.Token {
	return fl.Token
}
func (fl *FunctionLiteral) String() string {
	var builder strings.Builder

	builder.WriteString("fn(")
	if len(fl.Params) > 0 {
		builder.WriteString(fl.Params[0].Lexeme)
		for i := 1; i < len(fl.Params); i++ {
			builder.WriteString(", ")
			builder.WriteString(fl.Params[i].Lexeme)
		}
	}
	builder.WriteString(")")
	builder.WriteString(" ")
	builder.WriteString(fl.Body.String())

	return builder.String()
}

// -----------------------------------
type FunctionCall struct {
	Token  *token.Token
	Callee Expression
	Args   []Expression
}

func (fc *FunctionCall) expressionNode() {}
func (fc *FunctionCall) Anchor() *token.Token {
	return fc.Token
}
func (fc *FunctionCall) String() string {
	var builder strings.Builder

	builder.WriteString(fc.Callee.String())
	builder.WriteString("(")
	if len(fc.Args) > 0 {
		builder.WriteString(fc.Args[0].String())
		for i := 1; i < len(fc.Args); i++ {
			builder.WriteString(", ")
			builder.WriteString(fc.Args[i].String())
		}
	}
	builder.WriteString(")")

	return builder.String()
}
