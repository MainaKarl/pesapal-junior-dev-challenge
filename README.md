# MiniShop — Custom RDBMS & Shopping Web App

MiniShop is a learning-focused systems project implementing a lightweight RDBMS from scratch in Kotlin, coupled with a minimal shopping web application.

## Project Structure

- **db/**: Custom RDBMS Engine
  - `parser/`: Tokenizer, Lexer, Parser (SQL -> AST)
  - `ast/`: Abstract Syntax Tree definitions
  - `executor/`: Query Execution Logic (Select, Insert, Joins)
  - `storage/`: Components (Database, Table, Row)
  - `index/`: HashIndex implementation
  - `repl/`: Interactive Terminal Interface
- **web/**: Shopping Web Application (Ktor)
  - `routes/`: API Endpoints
  - `models/`: Data Transfer Objects
  - `Server.kt`: Application Setup
- **Main.kt**: Entry point starting both REPL and Web Server.

## Features

- **SQL Support**: CREATE TABLE, INSERT, SELECT (w/ WHERE, JOIN), UPDATE, DELETE.
- **Indexing**: Hash-based indexes for Primary Keys and Unique columns.
- **Joins**: Nested-loop join algorithm supported.
- **Web API**: RESTful endpoints for Products and Orders.

## How to Run

1. **Build**:
   ```bash
   gradle build
   ```

2. **Run**:
   ```bash
   gradle run
   ```
   
   This will start:
   - **REPL**: Interactive SQL shell in the terminal (`db> `).
   - **Web Server**: HTTP server at `http://localhost:8080`.

## Example Usage

### REPL
```sql
db> SELECT * FROM products;
db> INSERT INTO products VALUES (10, 'Headphones', 5000, 5);
db> SELECT users.name, orders.id FROM users JOIN orders ON users.id = orders.user_id;
```

### Web API
- **List Products**: `GET http://localhost:8080/products`
- **Create Order**: `POST http://localhost:8080/orders` (JSON body)
