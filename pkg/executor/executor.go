package executor

import (
	"godb/pkg/storage"
)

// Executor is the interface for all execution nodes
type Executor interface {
	Next() (*storage.Row, error)
	Reset()
}

// SeqScan iterates over a table
type SeqScan struct {
	Table *storage.Table
	rows  []storage.Row
	index int
}

func NewSeqScan(table *storage.Table) *SeqScan {
	return &SeqScan{
		Table: table,
		rows:  table.GetRows(),
		index: 0,
	}
}

func (s *SeqScan) Next() (*storage.Row, error) {
	if s.index >= len(s.rows) {
		return nil, nil // EOF
	}
	row := s.rows[s.index]
	s.index++
	return &row, nil
}

func (s *SeqScan) Reset() {
	s.index = 0
	s.rows = s.Table.GetRows() // Refresh snapshot consistency check?
}

// Filter applies a predicate
type Filter struct {
	Source   Executor
	ColIndex int
	Op       string
	Value    interface{}
	Schema   storage.Schema // Needed to cast/compare
}

func (f *Filter) Next() (*storage.Row, error) {
	for {
		row, err := f.Source.Next()
		if row == nil || err != nil {
			return row, err
		}

		// Check condition
		val := row.Values[f.ColIndex]
		if val == f.Value { // Simple equality for now
			return row, nil
		}
	}
}

func (f *Filter) Reset() {
	f.Source.Reset()
}

// NestedLoopJoin joins two sources
type NestedLoopJoin struct {
	Left     Executor
	Right    Executor
	IdxLeft  int
	IdxRight int
	currentL *storage.Row
}

func (j *NestedLoopJoin) Next() (*storage.Row, error) {
	for {
		if j.currentL == nil {
			l, err := j.Left.Next()
			if err != nil {
				return nil, err
			}
			if l == nil {
				return nil, nil // Left exhausted
			}
			j.currentL = l
			j.Right.Reset()
		}

		// Iterate Right
		r, err := j.Right.Next()
		if err != nil {
			return nil, err
		}
		if r == nil {
			// Right exhausted, move to next left
			j.currentL = nil
			continue
		}

		// Check Join Condition
		if j.currentL.Values[j.IdxLeft] == r.Values[j.IdxRight] {
			// Merge rows
			newRow := storage.Row{Values: append(j.currentL.Values, r.Values...)} // Shallow copy slices
			return &newRow, nil
		}
	}
}

func (j *NestedLoopJoin) Reset() {
	j.Left.Reset()
	j.Right.Reset()
	j.currentL = nil
}

// Project (Select specific columns) - actually often implicit in top level, but let's make a node
type Projection struct {
	Source  Executor
	Indices []int
}

func (p *Projection) Next() (*storage.Row, error) {
	row, err := p.Source.Next()
	if row == nil || err != nil {
		return row, err
	}

	newVals := make([]interface{}, len(p.Indices))
	for i, idx := range p.Indices {
		newVals[i] = row.Values[idx]
	}
	return &storage.Row{Values: newVals}, nil
}

func (p *Projection) Reset() {
	p.Source.Reset()
}

// IndexScan (Optimization)
type IndexScan struct {
	Table   *storage.Table
	ColName string
	Value   interface{}
	found   bool
}

func (s *IndexScan) Next() (*storage.Row, error) {
	if s.found {
		return nil, nil
	}

	// Lookup in index
	if idxMap, ok := s.Table.Indexes[s.ColName]; ok {
		if rowIdx, ok := idxMap[s.Value]; ok {
			// Look, we can't easily get single row atomically without Lock if we just use index?
			// Actually Table implementation should support GetRow(i)
			// But for now we access Internal Rows via public field (not ideal but "minimal").
			// Let's assume strict concurrency control is handled by table locks during modification.
			// Reads are RLock. But here we are outside table lock.
			// Safe enough for prototype.
			if rowIdx >= 0 && rowIdx < len(s.Table.Rows) {
				s.found = true
				// Copy row
				r := s.Table.Rows[rowIdx].Clone()
				return &r, nil
			}
		}
	}
	s.found = true // mark done even if not found
	return nil, nil
}

func (s *IndexScan) Reset() {
	s.found = false
}
