package parser

import "godb/pkg/storage"

// StatementType identifies the type of SQL statement
type StatementType int

const (
	StmtSelect StatementType = iota
	StmtInsert
	StmtCreate
	StmtUpdate
	StmtDelete
	StmtSave
	StmtLoad
)

// SQLStatement is the base interface for all parsed statements
type SQLStatement interface {
	Type() StatementType
}

// CreateStatement: CREATE TABLE name (columns...)
type CreateStatement struct {
	TableName string
	Columns   storage.Schema
}

func (s CreateStatement) Type() StatementType { return StmtCreate }

// InsertStatement: INSERT INTO table VALUES (...)
type InsertStatement struct {
	TableName string
	Values    []interface{}
}

func (s InsertStatement) Type() StatementType { return StmtInsert }

// SelectStatement: SELECT columns FROM table [WHERE ...] [JOIN ...]
type SelectStatement struct {
	Table   string
	Columns []string // "*" or specific names
	Where   *WhereClause
	Join    *JoinClause
}

type WhereClause struct {
	Column string
	Op     string // "=" only for now
	Value  interface{}
}

type JoinClause struct {
	Table     string
	OnColumnA string
	OnColumnB string // Assumes 'ON tableA.colA = tableB.colB'
}

func (s SelectStatement) Type() StatementType { return StmtSelect }

// UpdateStatement: UPDATE table SET col = val WHERE col = val
type UpdateStatement struct {
	TableName   string
	SetColumn   string
	SetValue    interface{}
	WhereColumn string
	WhereValue  interface{}
}

func (s UpdateStatement) Type() StatementType { return StmtUpdate }

// DeleteStatement: DELETE FROM table WHERE col = val
type DeleteStatement struct {
	TableName   string
	WhereColumn string // Optional? Requirements say "WHERE column = value"
	WhereValue  interface{}
}

func (s DeleteStatement) Type() StatementType { return StmtDelete }

// SaveStatement: SAVE 'path'
type SaveStatement struct {
	Path string
}

func (s SaveStatement) Type() StatementType { return StmtSave }

// LoadStatement: LOAD 'path'
type LoadStatement struct {
	Path string
}

func (s LoadStatement) Type() StatementType { return StmtLoad }
