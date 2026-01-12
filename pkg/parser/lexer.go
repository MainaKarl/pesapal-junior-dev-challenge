package parser

import (
	"strings"
)

type TokenType int

const (
	TokenIllegal TokenType = iota
	TokenEOF
	TokenIdentifier
	TokenKeyword
	TokenSymbol
	TokenString
	TokenNumber
)

type Token struct {
	Type    TokenType
	Literal string
}

type Lexer struct {
	input        string
	position     int
	readPosition int
	ch           byte
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition += 1
}

func (l *Lexer) NextToken() Token {
	l.skipWhitespace()

	var tok Token

	switch l.ch {
	case 0:
		tok.Literal = ""
		tok.Type = TokenEOF
	case '\'':
		tok.Type = TokenString
		tok.Literal = l.readString()
	case '=', '*', '(', ')', ',', ';', '.':
		tok.Type = TokenSymbol
		tok.Literal = string(l.ch)
		l.readChar()
	default:
		if isLetter(l.ch) {
			lit := l.readIdentifier()
			tok.Literal = lit
			// Check if keyword
			if isKeyword(lit) {
				tok.Type = TokenKeyword
			} else {
				tok.Type = TokenIdentifier
			}
			return tok
		} else if isDigit(l.ch) {
			tok.Type = TokenNumber
			tok.Literal = l.readNumber()
			return tok
		} else {
			tok = Token{Type: TokenIllegal, Literal: string(l.ch)}
			l.readChar()
		}
	}

	return tok
}

func (l *Lexer) readString() string {
	position := l.position + 1
	for {
		l.readChar()
		if l.ch == '\'' || l.ch == 0 {
			break
		}
	}
	str := l.input[position:l.position]
	l.readChar() // consume closing quote
	return str
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isLetter(l.ch) || isDigit(l.ch) || l.ch == '_' {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) readNumber() string {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func isLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z' || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

var keywords = map[string]bool{
	"SELECT": true, "FROM": true, "WHERE": true, "INSERT": true,
	"INTO": true, "VALUES": true, "CREATE": true, "TABLE": true,
	"UPDATE": true, "SET": true, "DELETE": true, "JOIN": true,
	"ON": true, "INT": true, "TEXT": true, "PRIMARY": true,
	"KEY": true, "UNIQUE": true, "AND": true, "SAVE": true, "LOAD": true,
}

func isKeyword(ident string) bool {
	return keywords[strings.ToUpper(ident)]
}
