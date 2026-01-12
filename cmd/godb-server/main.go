package main

import (
	"encoding/json"
	"fmt"
	"godb/pkg/parser"
	"godb/pkg/planner"
	"godb/pkg/storage"
	"log"
	"net/http"
)

var catalog *storage.Catalog

type QueryRequest struct {
	SQL string `json:"sql"`
}

type QueryResponse struct {
	Columns []string        `json:"columns,omitempty"`
	Rows    [][]interface{} `json:"rows,omitempty"`
	Error   string          `json:"error,omitempty"`
	Message string          `json:"message,omitempty"`
}

func main() {
	catalog = storage.NewCatalog()

	http.HandleFunc("/query", handleQuery)
	http.Handle("/", http.FileServer(http.Dir("./frontend"))) // Serve frontend from root

	fmt.Println("Server listening on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handleQuery(w http.ResponseWriter, r *http.Request) {
	// CORS
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid JSON body")
		return
	}

	// Execute
	l := parser.NewLexer(req.SQL)
	p := parser.NewParser(l)
	stmt, err := p.Parse()
	if err != nil {
		jsonError(w, fmt.Sprintf("Parse error: %v", err))
		return
	}

	pln := planner.NewPlanner(catalog)
	plan, err := pln.Plan(stmt)
	if err != nil {
		jsonError(w, fmt.Sprintf("Plan error: %v", err))
		return
	}

	rows, err := plan.Execute()
	if err != nil {
		jsonError(w, fmt.Sprintf("Runtime error: %v", err))
		return
	}

	// Format Output
	resp := QueryResponse{}

	if _, ok := stmt.(parser.SelectStatement); ok {
		// Convert storage rows to primitive slices
		var resultRows [][]interface{}
		for _, row := range rows {
			resultRows = append(resultRows, row.Values)
		}
		resp.Rows = resultRows
		// Columns would be nice but Plan doesn't strictly provide execution schema yet
	} else {
		count := 0
		if len(rows) > 0 {
			if i, ok := rows[0].Values[0].(int); ok {
				count = i
			}
		}
		if count >= 0 {
			resp.Message = fmt.Sprintf("Success (%d rows affected)", count)
		} else {
			resp.Message = "Success"
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func jsonError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(QueryResponse{Error: msg})
}
