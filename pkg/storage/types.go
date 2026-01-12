package storage

import (
	"fmt"
)

// DataType represents the supported column types
type DataType int

const (
	TypeInt DataType = iota
	TypeText
)

func (t DataType) String() string {
	switch t {
	case TypeInt:
		return "INT"
	case TypeText:
		return "TEXT"
	default:
		return "UNKNOWN"
	}
}

// ColumnDefinition defines the schema of a column
type ColumnDefinition struct {
	Name      string
	Type      DataType
	IsPrimary bool
	IsUnique  bool
}

// Row represents a single record in a table
type Row struct {
	Values []interface{}
}

// Clone returns a deep copy of the row (shallow for interface values since they are primitives)
func (r Row) Clone() Row {
	newValues := make([]interface{}, len(r.Values))
	copy(newValues, r.Values)
	return Row{Values: newValues}
}

// Schema represents a table schema
type Schema []ColumnDefinition

// ValidateValue checks if a value matches the column type
func (c ColumnDefinition) ValidateValue(v interface{}) error {
	switch c.Type {
	case TypeInt:
		if _, ok := v.(int); !ok {
			// Also allow int64, int32 etc for flexibility, but strictly cast to int for storage?
			// For simplicity, let's just demand the correct Go type or easy conversion.
			// Let's assume the parser handles strict typing or we do best effort here.
			// We will enforce strictness: expecting int or int64 from parser.
			switch v.(type) {
			case int, int64, int32:
				return nil
			default:
				return fmt.Errorf("column %s expects INT, got %T", c.Name, v)
			}
		}
	case TypeText:
		if _, ok := v.(string); !ok {
			return fmt.Errorf("column %s expects TEXT, got %T", c.Name, v)
		}
	}
	return nil
}
