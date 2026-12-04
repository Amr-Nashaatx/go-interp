package ast

import (
	"strings"

	"github.com/Amr-Nashaatx/go-interp/token"
)

// Statements satisfy both Node and Statement interfaces

type LetStatement struct {
	Token *token.Token
	Name  string
	Value Expression
}

func (ls *LetStatement) statementNode() {}

func (ls *LetStatement) Anchor() *token.Token {
	return ls.Token
}
func (ls *LetStatement) String() string {
	var builder strings.Builder

	builder.WriteString("let ")
	builder.WriteString(ls.Name)
	builder.WriteString(" = ")
	builder.WriteString(ls.Value.String())
	builder.WriteString(";")

	return builder.String()
}

// AssignStatement is anchored at its target's token. The target is a place to
// store into, so the evaluator never evaluates it as a read.
type AssignStatement struct {
	Target *Identifier
	Value  Expression
}

func (assign *AssignStatement) statementNode() {}
func (assign *AssignStatement) Anchor() *token.Token {
	return assign.Target.Token
}
func (assign *AssignStatement) String() string {
	var builder strings.Builder

	builder.WriteString(assign.Target.Name)
	builder.WriteString(" = ")
	builder.WriteString(assign.Value.String())
	builder.WriteString(";")

	return builder.String()
}

type ReturnStatement struct {
	Token *token.Token
	Value Expression
}

func (rs *ReturnStatement) statementNode() {}

func (rs *ReturnStatement) Anchor() *token.Token {
	return rs.Token
}
func (rs *ReturnStatement) String() string {
	var builder strings.Builder

	builder.WriteString("return ")
	builder.WriteString(rs.Value.String())
	builder.WriteString(";")
	return builder.String()
}

type ExpressionStatement struct {
	Token *token.Token
	Value Expression
}

func (es *ExpressionStatement) statementNode() {}

func (es *ExpressionStatement) Anchor() *token.Token {
	return es.Token
}
func (es *ExpressionStatement) String() string {
	var builder strings.Builder

	builder.WriteString(es.Value.String())
	builder.WriteString(";")

	return builder.String()
}

type Block struct {
	Token      *token.Token
	Statements []Statement
}

func (blk *Block) statementNode() {}

func (blk *Block) Add(stmt Statement) {
	blk.Statements = append(blk.Statements, stmt)
}

func (blk *Block) Anchor() *token.Token {
	return blk.Token
}

func (blk *Block) String() string {
	var builder strings.Builder

	builder.Write([]byte("{"))
	for _, stmt := range blk.Statements {
		builder.Write([]byte(" "))
		builder.Write([]byte(stmt.String()))
	}

	builder.Write([]byte(" }"))
	return builder.String()
}

// --------------------
type IfStatement struct {
	Token      *token.Token
	Cond       Expression
	Then       *Block
	ElseBranch Statement
}

func (ifStmt *IfStatement) statementNode() {}

func (ifStmt *IfStatement) Anchor() *token.Token {
	return ifStmt.Token
}
func (ifStmt *IfStatement) String() string {
	var builder strings.Builder

	builder.Write([]byte("if "))
	builder.Write([]byte(ifStmt.Cond.String() + " "))
	builder.Write([]byte(ifStmt.Then.String()))
	if ifStmt.ElseBranch != nil {
		builder.Write([]byte(" else "))
		builder.Write([]byte(ifStmt.ElseBranch.String()))
	}

	return builder.String()
}

// -----------------------------
type WhileStatement struct {
	Token *token.Token
	Cond  Expression
	Body  *Block
}

func (whileStmt *WhileStatement) statementNode() {}

func (whileStmt *WhileStatement) Anchor() *token.Token {
	return whileStmt.Token
}
func (whileStmt *WhileStatement) String() string {
	var builder strings.Builder

	builder.Write([]byte("while "))
	builder.Write([]byte(whileStmt.Cond.String() + " "))
	builder.Write([]byte(whileStmt.Body.String()))

	return builder.String()
}

// ---------------------------------
type ForStatement struct {
	Token  *token.Token
	Init   Statement
	Cond   Expression
	Update Statement
	Body   *Block
}

func (forStmt *ForStatement) statementNode() {}

func (forStmt *ForStatement) Anchor() *token.Token {
	return forStmt.Token
}
func (forStmt *ForStatement) String() string {
	var builder strings.Builder

	builder.Write([]byte("for "))
	if forStmt.Init != nil {
		builder.Write([]byte(forStmt.Init.String()))
	} else {
		builder.Write([]byte(";"))
	}
	if forStmt.Cond != nil {
		builder.Write([]byte(" "))
		builder.Write([]byte(forStmt.Cond.String()))
		builder.Write([]byte(";"))
	} else {
		builder.Write([]byte(";"))
	}
	if forStmt.Update != nil {
		builder.Write([]byte(" "))
		update := strings.Trim(forStmt.Update.String(), ";")
		builder.Write([]byte(update))
	}
	builder.Write([]byte(" "))
	builder.Write([]byte(forStmt.Body.String()))

	return builder.String()
}
