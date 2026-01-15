# MiniShop — Custom RDBMS & Shopping Web Application

MiniShop is a learning-focused systems project implementing a lightweight RDBMS from scratch in Kotlin, coupled with a minimal shopping web application powered by Ktor.

## 🚀 Getting Started

### Prerequisites
- JDK 17 or higher
- Kotlin 1.9+
- Gradle (Optional, wrapper included)

### How to Run
You can run the entire application (Database REPL + Web Server) using the Gradle wrapper:

```bash
./gradlew run
```

This command will:
1.  Build the project.
2.  Start the **Web Server** on port `8080`.
3.  Launch the **Interactive SQL REPL** in your terminal.

> **Note**: The web server runs in the background. The terminal will be occupied by the SQL REPL (`db>`). To stop both, type `exit` in the REPL or press `Ctrl+C`.

---

## 🌟 What to Expect

When the application is running, you have two primary ways to interact with the system:

### 1. Interactive SQL REPL
The terminal provides a direct interface to the custom RDBMS engine. You can execute SQL queries directly against the in-memory database.

**Supported Commands:**
-   `CREATE TABLE`: Define new tables with columns (INT, TEXT).
-   `INSERT INTO`: Add rows to tables.
-   `SELECT`: Query data with support for:
    -   `WHERE` clauses (basic comparison).
    -   `JOIN` (Inner joins supported).
-   `UPDATE`: Modify existing records.
-   `DELETE`: Remove records.

**Example Session:**
```sql
db> CREATE TABLE items (id INT, name TEXT);
db> INSERT INTO items VALUES (1, 'Widget');
db> SELECT * FROM items;
```

### 2. Web API (Port 8080)
The Ktor web server exposes RESTful endpoints to manage Products and Orders, persisting data to the same in-memory database engine.

#### Products API
-   **List All Products**
    -   `GET http://localhost:8080/products`
-   **Create Product**
    -   `POST http://localhost:8080/products`
    -   Body: `{ "id": 1, "name": "Laptop", "price": 1200, "stock": 50 }`
-   **Update Product**
    -   `PUT http://localhost:8080/products/{id}`
    -   Body: `{ "name": "Gaming Laptop", "price": 1500, "stock": 45 }`
-   **Delete Product**
    -   `DELETE http://localhost:8080/products/{id}`

#### Orders API
-   **Create Order**
    -   `POST http://localhost:8080/orders`
    -   Body:
        ```json
        {
          "userId": 1,
          "items": [
            { "productId": 1, "quantity": 2 }
          ]
        }
        ```
-   **Get Order Details** (Demonstrates Joins)
    -   `GET http://localhost:8080/orders/{id}`
    -   *Returns joined data from Orders, Users, Products, and OrderItems.*

---

## 📂 Project Structure

-   **`db/`**: The core RDBMS engine.
    -   `parser/`: SQL Tokenizer and Recursive Descent Parser.
    -   `executor/`: Query execution engine (interprets AST).
    -   `storage/`: In-memory data structures (Tables, Rows).
    -   `index/`: HashIndex implementation for primary/unique keys.
-   **`web/`**: Ktor application layer.
    -   `routes/`: API endpoint definitions.
    -   `models/`: Data Transfer Objects (DTOs).
-   **`Main.kt`**: Application entry point coordinating the REPL and Web Server.
