package parser

import (
	"fmt"
	"godb/pkg/storage"
	"strconv"
	"strings"
)

type Parser struct {
	l         *Lexer
	curToken  Token
	peekToken Token
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{l: l}
	// Read two tokens so curToken and peekToken are both set
	p.nextToken()
	p.nextToken()
	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) Parse() (SQLStatement, error) {
	switch p.curToken.Type {
	case TokenKeyword:
		return p.parseStatement()
	default:
		return nil, fmt.Errorf("unexpected token %v", p.curToken)
	}
}

func (p *Parser) parseStatement() (SQLStatement, error) {
	switch strings.ToUpper(p.curToken.Literal) {
	case "CREATE":
		return p.parseCreate()
	case "INSERT":
		return p.parseInsert()
	case "SELECT":
		return p.parseSelect()
	case "UPDATE":
		return p.parseUpdate()
	case "DELETE":
		return p.parseDelete()
	case "SAVE":
		return p.parseSave()
	case "LOAD":
		return p.parseLoad()
	default:
		return nil, fmt.Errorf("unknown statement %s", p.curToken.Literal)
	}
}

func (p *Parser) parseCreate() (SQLStatement, error) {
	// CREATE TABLE name (col type [PK|UNIQUE], ...)
	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "TABLE" {
		return nil, fmt.Errorf("expected TABLE after CREATE")
	}

	if !p.expectPeek(TokenIdentifier) {
		return nil, fmt.Errorf("expected table name")
	}
	tableName := p.curToken.Literal

	if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "(" {
		return nil, fmt.Errorf("expected (")
	}

	var columns storage.Schema

	for {
		// Column Name
		if !p.expectPeek(TokenIdentifier) {
			return nil, fmt.Errorf("expected column name")
		}
		colName := p.curToken.Literal

		// Column Type
		if !p.expectPeek(TokenKeyword) {
			return nil, fmt.Errorf("expected column type")
		}
		typeStr := strings.ToUpper(p.curToken.Literal)
		var dtype storage.DataType
		switch typeStr {
		case "INT":
			dtype = storage.TypeInt
		case "TEXT":
			dtype = storage.TypeText
		default:
			return nil, fmt.Errorf("unknown type %s", typeStr)
		}

		colDef := storage.ColumnDefinition{Name: colName, Type: dtype}

		// Constraints (Opt)
		// Checking for PRIMARY KEY or UNIQUE
		if p.peekTokenIs(TokenKeyword) {
			p.nextToken()
			constraint := strings.ToUpper(p.curToken.Literal)
			if constraint == "PRIMARY" {
				if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "KEY" {
					return nil, fmt.Errorf("expected KEY after PRIMARY")
				}
				colDef.IsPrimary = true
			} else if constraint == "UNIQUE" {
				colDef.IsUnique = true
			} else {
				// Not a constraint, maybe next column? Oops parser logic might need to backup or lookahead better.
				// But our syntax is CREATE TABLE name (col type [constraint], ...)
				// So if it's not , or ), it might be start of next column if constraint missing?
				// Actually constraints are tokens like PRIMARY, UNIQUE.
				// If p.peekToken is comma or paren, no constraint.
				// My logic: if peek is keyword, consume it.
				// If it wasn't a constraint, we just consumed the next column's name? No, keywords are reserved.
				// Column names CANNOT be keywords.
			}
		}

		columns = append(columns, colDef)

		if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == "," {
			p.nextToken()
			continue
		} else if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == ")" {
			p.nextToken()
			break
		} else {
			return nil, fmt.Errorf("expected , or ) after column definition")
		}
	}

	return CreateStatement{TableName: tableName, Columns: columns}, nil
}

func (p *Parser) parseInsert() (SQLStatement, error) {
	// INSERT INTO table VALUES (v1, v2)
	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "INTO" {
		return nil, fmt.Errorf("expected INTO")
	}
	if !p.expectPeek(TokenIdentifier) {
		return nil, fmt.Errorf("expected table name")
	}
	tableName := p.curToken.Literal

	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "VALUES" {
		return nil, fmt.Errorf("expected VALUES")
	}
	if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "(" {
		return nil, fmt.Errorf("expected (")
	}

	var values []interface{}
	for {
		p.nextToken()
		// Expect literal
		val, err := p.parseLiteral()
		if err != nil {
			return nil, err
		}
		values = append(values, val)

		if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == "," {
			p.nextToken()
			continue
		} else if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == ")" {
			p.nextToken()
			break
		} else {
			return nil, fmt.Errorf("expected , or )")
		}
	}

	return InsertStatement{TableName: tableName, Values: values}, nil
}

func (p *Parser) parseSelect() (SQLStatement, error) {
	// SELECT col1, col2 FROM table [WHERE ...] [JOIN ...]
	var cols []string

	// Parse columns
	for {
		p.nextToken()
		if p.curToken.Type == TokenSymbol && p.curToken.Literal == "*" {
			cols = append(cols, "*")
		} else if p.curToken.Type == TokenIdentifier {
			cols = append(cols, p.curToken.Literal)
		} else {
			return nil, fmt.Errorf("expected column name or *")
		}

		if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == "," {
			p.nextToken()
			continue
		} else {
			break
		}
	}

	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "FROM" {
		return nil, fmt.Errorf("expected FROM")
	}
	if !p.expectPeek(TokenIdentifier) {
		return nil, fmt.Errorf("expected table name")
	}
	tableName := p.curToken.Literal

	stmt := SelectStatement{Table: tableName, Columns: cols}

	// JOIN
	if p.peekTokenIs(TokenKeyword) && strings.ToUpper(p.peekToken.Literal) == "JOIN" {
		p.nextToken()
		// JOIN table ON t1.c1 = t2.c2
		if !p.expectPeek(TokenIdentifier) {
			return nil, fmt.Errorf("expected joined table name")
		}
		joinTable := p.curToken.Literal

		if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "ON" {
			return nil, fmt.Errorf("expected ON")
		}

		// Parse t1.c1 = t2.c2
		// For simplicity, we assume format: colA = colB.
		// Actually the prompt says: "tableA.col = tableB.col"
		// This means we need to parse compound identifiers or just treat strings with dot?
		// The Lexer treats dot? No, Lexer breaks on non-alphanumeric.
		// My lexer `readIdentifier` only does letters/digits/_.
		// If "table.col", lexer sees "table", ".", "col".
		p.nextToken()
		lhs := p.curToken.Literal
		if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == "." {
			p.nextToken() // .
			p.nextToken() // col
			lhs += "." + p.curToken.Literal
		}

		if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "=" {
			return nil, fmt.Errorf("expected = in JOIN ON")
		}

		p.nextToken()
		rhs := p.curToken.Literal
		if p.peekTokenIs(TokenSymbol) && p.peekToken.Literal == "." {
			p.nextToken() // .
			p.nextToken() // col
			rhs += "." + p.curToken.Literal
		}

		stmt.Join = &JoinClause{Table: joinTable, OnColumnA: lhs, OnColumnB: rhs}
	}

	// WHERE
	if p.peekTokenIs(TokenKeyword) && strings.ToUpper(p.peekToken.Literal) == "WHERE" {
		p.nextToken()
		// col = val
		p.nextToken()
		col := p.curToken.Literal // Should be identifier

		if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "=" {
			return nil, fmt.Errorf("expected = in WHERE")
		}

		p.nextToken()
		val, err := p.parseLiteral()
		if err != nil {
			return nil, err
		}

		stmt.Where = &WhereClause{Column: col, Op: "=", Value: val}
	}

	return stmt, nil
}

func (p *Parser) parseUpdate() (SQLStatement, error) {
	// UPDATE table SET col = val WHERE col = val
	if !p.expectPeek(TokenIdentifier) {
		return nil, fmt.Errorf("expected table name")
	}
	tableName := p.curToken.Literal

	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "SET" {
		return nil, fmt.Errorf("expected SET")
	}

	if !p.expectPeek(TokenIdentifier) {
		return nil, fmt.Errorf("expected column name")
	}
	setCol := p.curToken.Literal

	if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "=" {
		return nil, fmt.Errorf("expected =")
	}

	p.nextToken()
	setVal, err := p.parseLiteral()
	if err != nil {
		return nil, err
	}

	stmt := UpdateStatement{TableName: tableName, SetColumn: setCol, SetValue: setVal}

	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "WHERE" {
		return nil, fmt.Errorf("expected WHERE")
	}
	// col = val
	p.nextToken()
	stmt.WhereColumn = p.curToken.Literal

	if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "=" {
		return nil, fmt.Errorf("expected =")
	}

	p.nextToken()
	wVal, err := p.parseLiteral()
	if err != nil {
		return nil, err
	}
	stmt.WhereValue = wVal

	return stmt, nil
}

func (p *Parser) parseDelete() (SQLStatement, error) {
	// DELETE FROM table WHERE col = val
	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "FROM" {
		return nil, fmt.Errorf("expected FROM")
	}
	if !p.expectPeek(TokenIdentifier) {
		return nil, fmt.Errorf("expected table name")
	}
	tableName := p.curToken.Literal

	stmt := DeleteStatement{TableName: tableName}

	if !p.expectPeek(TokenKeyword) || strings.ToUpper(p.curToken.Literal) != "WHERE" {
		return nil, fmt.Errorf("expected WHERE")
	}

	p.nextToken()
	stmt.WhereColumn = p.curToken.Literal

	if !p.expectPeek(TokenSymbol) || p.curToken.Literal != "=" {
		return nil, fmt.Errorf("expected =")
	}

	p.nextToken()
	val, err := p.parseLiteral()
	if err != nil {
		return nil, err
	}
	stmt.WhereValue = val

	return stmt, nil
}

func (p *Parser) parseLiteral() (interface{}, error) {
	switch p.curToken.Type {
	case TokenNumber:
		return strconv.Atoi(p.curToken.Literal)
	case TokenString:
		return p.curToken.Literal, nil
	default:
		return nil, fmt.Errorf("expected literal, got %v", p.curToken)
	}
}

func (p *Parser) parseSave() (SQLStatement, error) {
	// SAVE 'path'
	// Expect string literal
	p.nextToken() // skip SAVE
	if p.curToken.Type != TokenString {
		// Maybe users type: SAVE filename (as identifier)?
		// Let's support identifier or string
		if p.curToken.Type == TokenIdentifier {
			return SaveStatement{Path: p.curToken.Literal}, nil
		}
		return nil, fmt.Errorf("expected filename string")
	}
	return SaveStatement{Path: p.curToken.Literal}, nil
}

func (p *Parser) parseLoad() (SQLStatement, error) {
	// LOAD 'path'
	p.nextToken() // skip LOAD
	if p.curToken.Type != TokenString {
		if p.curToken.Type == TokenIdentifier {
			return LoadStatement{Path: p.curToken.Literal}, nil
		}
		return nil, fmt.Errorf("expected filename string")
	}
	return LoadStatement{Path: p.curToken.Literal}, nil
}

func (p *Parser) expectPeek(t TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	}
	return false
}

func (p *Parser) peekTokenIs(t TokenType) bool {
	return p.peekToken.Type == t
}
