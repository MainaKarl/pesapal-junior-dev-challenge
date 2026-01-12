package parser

import (
	"testing"
)

func TestParseCreate(t *testing.T) {
	input := "CREATE TABLE users (id INT PRIMARY KEY, name TEXT UNIQUE, age INT)"
	l := NewLexer(input)
	p := NewParser(l)
	stmt, err := p.Parse()

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	createStmt, ok := stmt.(CreateStatement)
	if !ok {
		t.Fatalf("Expected CreateStatement, got %T", stmt)
	}

	if createStmt.TableName != "users" {
		t.Errorf("Expected table 'users', got %s", createStmt.TableName)
	}

	if len(createStmt.Columns) != 3 {
		t.Errorf("Expected 3 columns, got %d", len(createStmt.Columns))
	}

	if !createStmt.Columns[0].IsPrimary {
		t.Errorf("Expected first column to be PRIMARY KEY")
	}
	if !createStmt.Columns[1].IsUnique {
		t.Errorf("Expected second column to be UNIQUE")
	}
}

func TestParseInsert(t *testing.T) {
	input := "INSERT INTO users VALUES (1, 'Alice')"
	l := NewLexer(input)
	p := NewParser(l)
	stmt, err := p.Parse()

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	insertStmt, ok := stmt.(InsertStatement)
	if !ok {
		t.Fatalf("Expected InsertStatement, got %T", stmt)
	}

	if insertStmt.TableName != "users" {
		t.Errorf("Expected table 'users', got %s", insertStmt.TableName)
	}
	if len(insertStmt.Values) != 2 {
		t.Errorf("Expected 2 values, got %d", len(insertStmt.Values))
	}
	if insertStmt.Values[1] != "Alice" {
		t.Errorf("Expected 'Alice', got %v", insertStmt.Values[1])
	}
}

func TestParseSelect(t *testing.T) {
	input := "SELECT id, name FROM users WHERE id = 1"
	l := NewLexer(input)
	p := NewParser(l)
	stmt, err := p.Parse()

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	sel, ok := stmt.(SelectStatement)
	if !ok {
		t.Fatalf("Expected SelectStatement, got %T", stmt)
	}

	if sel.Table != "users" {
		t.Errorf("Expected table 'users', got %s", sel.Table)
	}
	if len(sel.Columns) != 2 {
		t.Errorf("Expected 2 columns, got %d", len(sel.Columns))
	}
	if sel.Where == nil {
		t.Fatal("Expected Where clause, got nil")
	}
	if sel.Where.Column != "id" || sel.Where.Value != 1 {
		t.Errorf("Where clause incorrect: %v", sel.Where)
	}
}

func TestParseSave(t *testing.T) {
	input := "SAVE 'backup.json'"
	l := NewLexer(input)
	p := NewParser(l)
	stmt, err := p.Parse()

	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	s, ok := stmt.(SaveStatement)
	if !ok {
		t.Fatalf("Expected SaveStatement, got %T", stmt)
	}
	if s.Path != "backup.json" {
		t.Errorf("Expected path 'backup.json', got %s", s.Path)
	}
}
