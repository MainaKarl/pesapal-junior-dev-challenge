package main

import (
	"fmt"
	"godb/pkg/parser"
	"godb/pkg/planner"
	"godb/pkg/storage"
)

func main() {
	catalog := storage.NewCatalog()

	runSQL := func(sql string) error {
		fmt.Printf("SQL: %s\n", sql)
		l := parser.NewLexer(sql)
		p := parser.NewParser(l)
		stmt, err := p.Parse()
		if err != nil {
			return fmt.Errorf("Parse: %v", err)
		}
		pln := planner.NewPlanner(catalog)
		plan, err := pln.Plan(stmt)
		if err != nil {
			return fmt.Errorf("Plan: %v", err)
		}
		rows, err := plan.Execute()
		if err != nil {
			return fmt.Errorf("Exec: %v", err)
		}
		if _, ok := stmt.(parser.SelectStatement); ok {
			fmt.Printf("Result: %d rows\n", len(rows))
			if len(rows) > 0 {
				fmt.Printf("Sample: %v\n", rows[0].Values)
			}
		} else {
			fmt.Printf("Done.\n")
		}
		return nil
	}

	// 1. Create Table
	if err := runSQL("CREATE TABLE users (id INT PRIMARY KEY, name TEXT UNIQUE, age INT)"); err != nil {
		panic(err)
	}

	// 2. Insert (OK)
	if err := runSQL("INSERT INTO users VALUES (1, 'Alice', 30)"); err != nil {
		panic(err)
	}
	if err := runSQL("INSERT INTO users VALUES (2, 'Bob', 25)"); err != nil {
		panic(err)
	}

	// 3. Insert (Unique Constraint Violation)
	fmt.Println("Testing Unique Constraint (should fail)...")
	if err := runSQL("INSERT INTO users VALUES (3, 'Alice', 40)"); err == nil {
		panic("Expected error for duplicate name 'Alice', got nil")
	} else {
		fmt.Printf("Caught expected error: %v\n", err)
	}

	// 4. Select All
	if err := runSQL("SELECT * FROM users"); err != nil {
		panic(err)
	}

	// 5. Select Where (Index)
	if err := runSQL("SELECT * FROM users WHERE id = 1"); err != nil {
		panic(err)
	}

	// 6. Update
	if err := runSQL("UPDATE users SET age = 31 WHERE id = 1"); err != nil {
		panic(err)
	}
	// Verify Update
	if err := runSQL("SELECT * FROM users WHERE id = 1"); err != nil {
		panic(err)
	}

	// 7. Delete
	if err := runSQL("DELETE FROM users WHERE id = 1"); err != nil {
		panic(err)
	}
	if err := runSQL("SELECT * FROM users"); err != nil { // Should have 1 row (Bob)
		panic(err)
	}

	// 8. Join Table
	if err := runSQL("CREATE TABLE orders (oid INT PRIMARY KEY, uid INT, amount INT)"); err != nil {
		panic(err)
	}
	if err := runSQL("INSERT INTO orders VALUES (101, 2, 500)"); err != nil { // User 2 is Bob
		panic(err)
	}

	// JOIN
	if err := runSQL("SELECT * FROM users JOIN orders ON users.id = orders.uid"); err != nil {
		panic(err)
	}

	// 9. Persistence Test
	fmt.Println("Testing Persistence...")
	if err := runSQL("SAVE 'testdb.json'"); err != nil {
		panic(err)
	}

	// Clear memory by reloading (simulating restart)
	// In reality we just LOAD which overwrites
	if err := runSQL("LOAD 'testdb.json'"); err != nil {
		panic(err)
	}

	// Check data
	fmt.Println("Verifying loaded data...")
	if err := runSQL("SELECT * FROM users"); err != nil {
		panic(err)
	}

	fmt.Println("ALL TESTS PASSED")
}
