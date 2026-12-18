package parser

import (
	"fmt"

	"github.com/Amr-Nashaatx/go-interp/ast"
	"github.com/Amr-Nashaatx/go-interp/diag"
	"github.com/Amr-Nashaatx/go-interp/token"
)

type Strategy interface {
	expression(p *Parser) ast.Expression
}

var (
	Descent Strategy = &descent{}
	Pratt   Strategy = &pratt{}
)

type TokenSource interface {
	NextToken() *token.Token
}

type Parser struct {
	src       TokenSource
	next      *token.Token
	strategy  Strategy
	errorList diag.ErrorList

	i         bool
	callDepth int
}

func (p *Parser) Interactive() *Parser {
	p.i = true
	return p
}
func New(src TokenSource, s Strategy) *Parser {
	return &Parser{src: src, strategy: s, next: src.NextToken()}
}

func (p *Parser) peek() *token.Token {
	return p.next
}

func (p *Parser) consume() *token.Token {
	prev := p.next
	p.next = p.src.NextToken()
	return prev
}

// describe renders a token for the "found ..." part of an error message: its
// quoted lexeme, or "end of input" for EOF, whose lexeme is empty.
func describe(t *token.Token) string {
	if t.Type == token.EOF {
		return "end of input"
	}
	return fmt.Sprintf("%q", t.Lexeme)
}

func (p *Parser) fail(msg string) {
	panic(&diag.Error{Line: p.next.Line, Col: p.next.Col, Msg: msg})
}

func (p *Parser) check(t token.TokenType) bool {
	if p.peek().Type == t {
		return true
	}
	return false
}

func (p *Parser) require(t token.TokenType) *token.Token {
	tok := p.peek()
	if tok.Type != t {
		p.fail(fmt.Sprintf("expected %v, found %v", t, describe(tok)))
	}
	return p.consume()
}

func (p *Parser) synchronise() {
	last := p.consume()
	for !p.check(token.EOF) {
		if last.Type == token.SEMICOLON {
			return
		}
		if p.check(token.LET) || p.check(token.RETURN) ||
			p.check(token.L_CURL_BRACE) || p.check(token.R_CURL_BRACE) ||
			p.check(token.WHILE) || p.check(token.IFCOND) || p.check(token.FOR) || p.check(token.FUNC) {
			return
		}
		last = p.consume()
	}
}

func (p *Parser) ParseProgram() (*ast.Program, error) {
	prog := &ast.Program{}
	for !p.check(token.EOF) {
		stmt := p.statement()
		if stmt != nil {
			prog.Statements = append(prog.Statements, stmt)
		}
	}
	return prog, p.errorList.Err()
}

func (p *Parser) statement() (s ast.Statement) {
	tok := p.peek()
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if _, ok := r.(*diag.Error); !ok { // r is not of our Error type, repanic
			panic(r)
		}

		p.errorList = append(p.errorList, r.(*diag.Error))
		p.synchronise()
		s = nil
	}()
	switch tok.Type {
	case token.FUNC:
		return p.functionDeclaration()
	case token.LET:
		return p.letStatement()
	case token.FOR:
		return p.forStatement()
	case token.IFCOND:
		return p.ifStatement()
	case token.WHILE:
		return p.whileStatement()
	case token.RETURN:
		return p.returnStatement()
	case token.L_CURL_BRACE:
		return p.block()
	default:
		return p.expressionStatement()
	}
}

func (p *Parser) functionDeclaration() ast.Statement {
	tok := p.consume()
	ident := p.require(token.IDENT)
	return &ast.LetStatement{Token: tok, Name: ident.Lexeme, Value: p.functionLiteral(tok)}
}
func (p *Parser) let() ast.Statement {
	tok := p.consume()
	ident := p.require(token.IDENT)
	p.require(token.ASSIGN)
	value := p.strategy.expression(p)

	return &ast.LetStatement{Token: tok, Name: ident.Lexeme, Value: value}
}
func (p *Parser) letStatement() ast.Statement {
	l := p.let()
	p.require(token.SEMICOLON)
	return l
}

func (p *Parser) returnStatement() ast.Statement {
	if p.callDepth == 0 {
		p.fail("return outside a function")
	}
	tok := p.consume() // RETURN keyword
	value := p.strategy.expression(p)
	p.require(token.SEMICOLON)
	return &ast.ReturnStatement{Token: tok, Value: value}
}

func (p *Parser) ifStatement() ast.Statement {
	tok := p.consume()
	cond := p.strategy.expression(p)
	then := p.block()

	var elseBranch ast.Statement

	if p.peek().Type == token.ELSECOND {
		p.consume()
		if p.peek().Type == token.IFCOND {
			elseBranch = p.ifStatement()
		} else {
			elseBranch = p.block()
		}
	}

	return &ast.IfStatement{Token: tok, Cond: cond, Then: then, ElseBranch: elseBranch}
}

func (pars *Parser) functionLiteral(fn *token.Token) ast.Expression {
	pars.require(token.LEFT_PAREN)
	var params []*token.Token
	paramsSet := make(map[string]bool)
	if !pars.check(token.RIGHT_PAREN) {
		for {
			if ok := paramsSet[pars.peek().Lexeme]; ok {
				pars.fail(fmt.Sprintf("duplicate parameter %v", pars.peek().Lexeme))
			}
			param := pars.require(token.IDENT)
			paramsSet[param.Lexeme] = true
			params = append(params, param)
			if !pars.check(token.COMMA) {
				break
			}
			pars.consume()
		}
	}
	pars.require(token.RIGHT_PAREN)
	pars.callDepth += 1
	defer func() {
		pars.callDepth -= 1
	}()
	blk := pars.block()
	return &ast.FunctionLiteral{Token: fn, Params: params, Body: *blk}
}

func (p *Parser) whileStatement() ast.Statement {
	tok := p.consume()
	cond := p.strategy.expression(p)
	body := p.block()

	return &ast.WhileStatement{Token: tok, Cond: cond, Body: body}
}

func (p *Parser) forStatement() ast.Statement {
	anchor := p.consume()
	var init ast.Statement
	// parse init
	if p.check(token.SEMICOLON) {
		p.consume() // ;
		init = nil
	} else {
		init = p.statement()
	}

	var cond ast.Expression
	if p.check(token.SEMICOLON) {
		p.consume()
		cond = nil
	} else {
		cond = p.strategy.expression(p)
		p.require(token.SEMICOLON)
	}

	var update ast.Statement
	if p.check(token.L_CURL_BRACE) {
		update = nil
	} else {
		update = p.simple()
	}

	return &ast.ForStatement{Token: anchor, Init: init, Cond: cond, Update: update, Body: p.block()}
}

func (p *Parser) simple() ast.Statement {
	tok := p.peek()
	expr := p.strategy.expression(p)
	if p.check(token.ASSIGN) {
		ident, ok := expr.(*ast.Identifier)
		if !ok {
			p.fail(fmt.Sprintf("cannot assign to %v", expr))
		}
		p.require(token.ASSIGN)
		assignVal := p.strategy.expression(p)
		return &ast.AssignStatement{Target: ident, Value: assignVal}
	}
	return &ast.ExpressionStatement{Token: tok, Value: expr}
}
func (p *Parser) expressionStatement() ast.Statement {
	s := p.simple()
	// skip the ";" if the parsed statement is an expression and the i flag is on
	_, ok := s.(*ast.ExpressionStatement)
	if p.i && p.check(token.EOF) && ok {
		return s
	}
	p.require(token.SEMICOLON)
	return s
}

func (p *Parser) block() *ast.Block {
	tok := p.require(token.L_CURL_BRACE)
	blk := ast.Block{Token: tok}

	for !p.check(token.EOF) && !p.check(token.R_CURL_BRACE) {
		stmt := p.statement()
		if stmt != nil {
			blk.Add(stmt)
		}
	}

	p.require(token.R_CURL_BRACE)
	return &blk
}
