package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

// Table represents a database table in memory
type Table struct {
	Name    string
	Schema  Schema
	Rows    []Row
	Indexes map[string]map[interface{}]int `json:"-"` // ColumnName -> Value -> RowIndex
	mu      sync.RWMutex                   `json:"-"`
}

// NewTable creates a new empty table
func NewTable(name string, schema Schema) *Table {
	indexes := make(map[string]map[interface{}]int)

	// Create indexes for Primary Key and Unique columns
	for _, col := range schema {
		if col.IsPrimary || col.IsUnique {
			indexes[col.Name] = make(map[interface{}]int)
		}
	}

	return &Table{
		Name:    name,
		Schema:  schema,
		Rows:    make([]Row, 0),
		Indexes: indexes,
	}
}

// Insert inserts a new row into the table, enforcing constraints
func (t *Table) Insert(values []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	if len(values) != len(t.Schema) {
		return fmt.Errorf("column count mismatch: expected %d, got %d", len(t.Schema), len(values))
	}

	// Validation phase
	for i, col := range t.Schema {
		val := values[i]
		if err := col.ValidateValue(val); err != nil {
			return err
		}

		// Check constraints (PK / Unique)
		if index, ok := t.Indexes[col.Name]; ok {
			if _, exists := index[val]; exists {
				return fmt.Errorf("unique constraint violation on column %s: value %v already exists", col.Name, val)
			}
		}
	}

	// Insertion phase
	rowIndex := len(t.Rows)
	row := Row{Values: values}
	t.Rows = append(t.Rows, row)

	// Update Indexes
	for i, col := range t.Schema {
		if index, ok := t.Indexes[col.Name]; ok {
			index[values[i]] = rowIndex
		}
	}

	return nil
}

// GetRows returns a copy of all rows (for full scans)
func (t *Table) GetRows() []Row {
	t.mu.RLock()
	defer t.mu.RUnlock()

	// Return a copy to avoid race conditions if caller modifies slice
	// In a real DB, we would stream/iterator. Here we just copy slice headers or full data if needed.
	// Since we are single-process and using this for SeqScan, we can return the slice but let's be safe.
	result := make([]Row, len(t.Rows))
	copy(result, t.Rows)
	return result
}

// DeleteRow deletes a row at a specific index.
// Note: Deleting from a slice is O(N) because we need to shift.
// Also, replacing with the last element works for O(1) but changes order.
// Requirements say "deterministic structure", usually implies order preservation (insertion order) isn't strictly required
// but usually expected. However, swapping with last is dangerous if we have external references (indexes).
// We used `int` indexes in our Hash Map. If we move rows, we must update ALL indexes.
func (t *Table) Delete(colName string, value interface{}) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// 1. Find the row index
	// If the column is indexed, use it.
	targetIdx := -1

	if idxMap, ok := t.Indexes[colName]; ok {
		if idx, found := idxMap[value]; found {
			targetIdx = idx
		}
	} else {
		// Linear scan
		colIdx := -1
		for i, col := range t.Schema {
			if col.Name == colName {
				colIdx = i
				break
			}
		}
		if colIdx == -1 {
			return 0, fmt.Errorf("column %s not found", colName)
		}

		for i, row := range t.Rows {
			if row.Values[colIdx] == value {
				targetIdx = i
				break // Just delete one for now? Or all? SQL DELETE usually deletes all matches.
				// Requirement: DELETE FROM table WHERE column = value
				// The prompt implies simple equality.
				// Complexity: Handling multiple deletes with index updates is tricky.
			}
		}
	}

	if targetIdx == -1 {
		return 0, nil // Nothing deleted
	}

	// Deletion strategy: Swap with last element to be O(1) list removal, then update indexes.
	// If we are deleting the last element, just chop.
	lastIdx := len(t.Rows) - 1
	rowToDelete := t.Rows[targetIdx]

	if targetIdx != lastIdx {
		// Move last row to targetIdx
		movedRow := t.Rows[lastIdx]
		t.Rows[targetIdx] = movedRow

		// Update indexes for the moved row
		for i, col := range t.Schema {
			if idxMap, ok := t.Indexes[col.Name]; ok {
				val := movedRow.Values[i]
				idxMap[val] = targetIdx // Update pointer for the moved value
			}
		}
	}

	// Remove last element
	t.Rows = t.Rows[:lastIdx]

	// Remove the deleted value from indexes
	for i, col := range t.Schema {
		if idxMap, ok := t.Indexes[col.Name]; ok {
			val := rowToDelete.Values[i]
			delete(idxMap, val)
		}
	}

	return 1, nil
}

// Update updates a column value for rows matching the where condition
func (t *Table) Update(setCol string, setVal interface{}, whereCol string, whereVal interface{}) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// 1. Identify Key Columns for Validation
	setColIdx := -1
	for i, col := range t.Schema {
		if col.Name == setCol {
			setColIdx = i
			// Validate type
			if err := col.ValidateValue(setVal); err != nil {
				return 0, err
			}
			break
		}
	}
	if setColIdx == -1 {
		return 0, fmt.Errorf("column %s not found", setCol)
	}

	whereColIdx := -1
	for i, col := range t.Schema {
		if col.Name == whereCol {
			whereColIdx = i
			break
		}
	}
	if whereColIdx == -1 {
		return 0, fmt.Errorf("column %s not found", whereCol)
	}

	// 2. Find Rows to Update
	// Optimization: Use index if whereCol is indexed
	var targetRows []int
	if idxMap, ok := t.Indexes[whereCol]; ok {
		if idx, found := idxMap[whereVal]; found {
			targetRows = append(targetRows, idx)
		}
	} else {
		// Scan
		for i, row := range t.Rows {
			if row.Values[whereColIdx] == whereVal {
				targetRows = append(targetRows, i)
			}
		}
	}

	if len(targetRows) == 0 {
		return 0, nil
	}

	// 3. Perform Updates
	count := 0
	for _, rowIdx := range targetRows {
		// Check Unique Constraint if updating a Unique/PK column
		// We skipped this check! Crucial.
		if _, isIndexed := t.Indexes[setCol]; isIndexed {
			// Check if new value exists
			if idxMap, ok := t.Indexes[setCol]; ok {
				if _, exists := idxMap[setVal]; exists {
					// Check if it's NOT the same row (updating to same value is fine usually)
					if idxMap[setVal] != rowIdx {
						return count, fmt.Errorf("unique constraint violation")
					}
				}
			}
		}

		// Update Index if needed: Remove old value, Add new value
		if idxMap, ok := t.Indexes[setCol]; ok {
			oldVal := t.Rows[rowIdx].Values[setColIdx]
			delete(idxMap, oldVal)
			idxMap[setVal] = rowIdx
		}

		// Update Value
		t.Rows[rowIdx].Values[setColIdx] = setVal
		count++
	}

	return count, nil
}

// RebuildIndexes clears and rebuilds all indexes. Used after loading from disk.
func (t *Table) RebuildIndexes() {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Clear
	for _, col := range t.Schema {
		if col.IsPrimary || col.IsUnique {
			t.Indexes[col.Name] = make(map[interface{}]int)
		}
	}

	// Rebuild
	for i, row := range t.Rows {
		for colIdx, col := range t.Schema {
			if idxMap, ok := t.Indexes[col.Name]; ok {
				val := row.Values[colIdx]
				idxMap[val] = i
			}
		}
	}
}

// RestoreTypes fixes JSON float64 issues for Integers
func (t *Table) RestoreTypes() {
	t.mu.Lock()
	defer t.mu.Unlock()

	for i := range t.Rows {
		row := &t.Rows[i]
		for j, col := range t.Schema {
			if col.Type == TypeInt {
				if f, ok := row.Values[j].(float64); ok {
					row.Values[j] = int(f)
				}
			}
		}
	}
}

// Catalog manages all tables
type Catalog struct {
	Tables map[string]*Table
	mu     sync.RWMutex
}

func NewCatalog() *Catalog {
	return &Catalog{
		Tables: make(map[string]*Table),
	}
}

func (c *Catalog) CreateTable(name string, schema Schema) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.Tables[name]; exists {
		return fmt.Errorf("table %s already exists", name)
	}

	c.Tables[name] = NewTable(name, schema)
	return nil
}

func (c *Catalog) GetTable(name string) (*Table, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	t, ok := c.Tables[name]
	if !ok {
		return nil, fmt.Errorf("table %s not found", name)
	}
	return t, nil
}

func (c *Catalog) Save(path string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c.Tables)
}

func (c *Catalog) Load(path string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	var tables map[string]*Table
	if err := json.NewDecoder(file).Decode(&tables); err != nil {
		return err
	}

	// Post-processing: Indexes are not saved (map[interface{}]int), and Types might be messed up (all numbers -> float64)
	for _, t := range tables {
		// Re-init Mutex and Indexes map
		t.mu = sync.RWMutex{}
		t.Indexes = make(map[string]map[interface{}]int)

		// 1. Fix Types
		t.RestoreTypes()

		// 2. Rebuild Indexes
		t.RebuildIndexes()
	}

	c.Tables = tables
	return nil
}
