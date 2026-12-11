package parser

import (
	"monkey/ast"
	"monkey/lexer"
	"monkey/token"
)

type Parser struct {
	l *lexer.Lexer //instance of the lexer

	//currentToken and peekToken act exactly like the two "pointers" our lexer has
	currentToken token.Token //position
	peekToken    token.Token //peekPosition
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}

	//read two tokens, so currentToken and peekToken are both set
	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.currentToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	return nil
}
