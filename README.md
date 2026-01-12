# GoDB - Minimal RDBMS

GoDB is a minimal, in-memory Relational Database Management System written in Go. It demonstrates core database concepts including SQL parsing, query planning, execution plan generation, and storage management with indexing.

## Features

- **SQL Subset**: Supports `CREATE TABLE`, `INSERT`, `SELECT` (with `WHERE` and `JOIN`), `UPDATE`, `DELETE`.
- **Persistence**: Supports `SAVE` and `LOAD` commands to persist data to JSON.
- **In-Memory Storage**: Fast execution with strict schema validation.
- **Indexing**: Hash-based indexes for `PRIMARY KEY` and `UNIQUE` constraints to enforce data integrity and speed up lookups.
- **Planner & Optimizer**: Basic query optimizer that selects `IndexScan` over `SeqScan` when applicable.
- **Interfaces**:
  - Interactive CLI **REPL**.
  - **HTTP API** for remote execution.
  - **Web Frontend** for visual interaction.

## Architecture

The system is modularized into the following components:

1.  **Parser (`pkg/parser`)**:
    - **Lexer**: Tokenizes raw SQL strings.
    - **Parser**: Implements a recursive descent parser to generate an Abstract Syntax Tree (AST).
2.  **Planner (`pkg/planner`)**:
    - Validates tables and columns against the Catalog.
    - Converts AST into an optimal **Execution Plan** (e.g., choosing `IndexScan`).
3.  **Execution Engine (`pkg/executor`)**:
    - Implements the Iterator model (Volcano).
    - Nodes: `SeqScan`, `IndexScan`, `Filter`, `NestedLoopJoin`, `Projection`.
4.  **Storage Engine (`pkg/storage`)**:
    - Manages `Table` schemas and data (`Row`s).
    - Maintains `Indexes` (`map[value]rowIndex`) for O(1) constraints and lookups.

## Supported Syntax

```sql
-- DDL
CREATE TABLE users (id INT PRIMARY KEY, name TEXT UNIQUE, age INT);

-- DML
INSERT INTO users VALUES (1, 'Alice', 30);
SELECT * FROM users;
SELECT name FROM users WHERE id = 1; -- Uses Index
UPDATE users SET age = 31 WHERE id = 1;
DELETE FROM users WHERE id = 1;

-- JOIN
SELECT * FROM users JOIN orders ON users.id = orders.user_id;

-- Persistence
SAVE 'db.json';
LOAD 'db.json';
```

## Setup & Usage

### Prerequisites
- Go 1.18+

### 1. Run REPL
Interactive command line interface.

```bash
go run cmd/godb-repl/main.go
```

Usage:
```
db> CREATE TABLE t1 (id INT PRIMARY KEY);
db> INSERT INTO t1 VALUES (100);
db> SELECT * FROM t1;
```

### 2. Run Web App
Starts the HTTP API server and serves the frontend.

```bash
go run cmd/godb-server/main.go
```

- Open [http://localhost:8080](http://localhost:8080) in your browser.
- Use the **Quick CRUD Demo** to Create Table, Insert, and Visualize data.
- Use the **SQL Console** for custom queries.

## Known Limitations & Out of Scope
- **Transactions**: No support for BEGIN, COMMIT, ROLLBACK. ACID properties is not guaranteed.
- **Concurrency Control**: Basic table-level locking only. No row-level locking or MVCC.
- **Query Optimization**: Minimal optimizer (IndexScan vs SeqScan). No cost-based optimization.

## Credits
- **Libraries**: Built using Go standard libraries (`strings`, `strconv`, `net/http`, `sync`, `text/tabwriter`).
- **Frontend**: Vanilla JS/CSS.
- **AI Tools**: Development assisted by Google Deepmind's Agentic AI.
