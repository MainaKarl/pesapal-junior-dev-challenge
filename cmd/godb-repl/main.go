package main

import (
	"bufio"
	"fmt"
	"godb/pkg/parser"
	"godb/pkg/planner"
	"godb/pkg/storage"
	"os"
	"strings"
	"text/tabwriter"
)

func main() {
	fmt.Println("Welcome to GoDB. Type 'exit' to quit.")

	catalog := storage.NewCatalog()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("db> ")
		if !scanner.Scan() {
			break
		}
		line := scanner.Text()
		if strings.TrimSpace(strings.ToLower(line)) == "exit" {
			break
		}
		if len(strings.TrimSpace(line)) == 0 {
			continue
		}

		// 1. Lexing & Parsing
		l := parser.NewLexer(line)
		p := parser.NewParser(l)
		stmt, err := p.Parse()
		if err != nil {
			fmt.Printf("Parse Error: %v\n", err)
			continue
		}

		// 2. Planning
		pln := planner.NewPlanner(catalog)
		execPlan, err := pln.Plan(stmt)
		if err != nil {
			fmt.Printf("Plan Error: %v\n", err)
			continue
		}

		// 3. Execution
		rows, err := execPlan.Execute()
		if err != nil {
			fmt.Printf("Runtime Error: %v\n", err)
			continue
		}

		// 4. Output
		printResult(stmt, rows)
	}
}

func printResult(stmt parser.SQLStatement, rows []storage.Row) {
	if _, ok := stmt.(parser.SelectStatement); ok {
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)

		// Columns?
		// We don't have column names in "rows".
		// If we want columns, Plan should return them or we just print data.
		// For now, just print values tab separated.
		// NOTE: In a real DB, Execution result includes Schema.
		// My `ExecutionPlan` interface is `[]Row`.
		// I will just print the data rows.

		for _, row := range rows {
			var fields []string
			for _, v := range row.Values {
				fields = append(fields, fmt.Sprintf("%v", v))
			}
			fmt.Fprintln(w, strings.Join(fields, "\t"))
		}
		w.Flush()
		fmt.Printf("(%d rows)\n", len(rows))
	} else {
		// Insert/Update/Delete/Create
		// Usually returns a single row with Count (except Create).
		if len(rows) > 0 && len(rows[0].Values) > 0 {
			val := rows[0].Values[0]
			if i, ok := val.(int); ok {
				if i >= 0 {
					fmt.Printf("OK, %d rows affected\n", i)
				} else {
					fmt.Println("OK")
				}
			} else {
				fmt.Println("OK")
			}
		} else {
			fmt.Println("OK")
		}
	}
}
