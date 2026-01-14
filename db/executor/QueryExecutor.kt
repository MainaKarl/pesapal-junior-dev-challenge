package db.executor

import db.ast.*
import db.storage.Database
import db.storage.Table
import db.storage.Row
import db.index.HashIndex

object QueryExecutor {
    fun execute(statement: Statement): QueryResult {
        return try {
            when (statement) {
                is CreateTable -> executeCreate(statement)
                is Insert -> executeInsert(statement)
                is Select -> executeSelect(statement)
                is Update -> executeUpdate(statement)
                is Delete -> executeDelete(statement)
            }
        } catch (e: Exception) {
            QueryResult.Error(e.message ?: "Unknown error")
        }
    }

    private fun executeCreate(stmt: CreateTable): QueryResult {
        val table = Table(stmt.name, stmt.columns)
        Database.createTable(table)
        return QueryResult.Message("Table ${stmt.name} created.")
    }

    private fun executeInsert(stmt: Insert): QueryResult {
        val table = Database.getTable(stmt.table)
        table.insert(stmt.values)
        return QueryResult.Message("Inserted 1 row into ${stmt.table}.")
    }

    private fun executeSelect(stmt: Select): QueryResult {
        // 1. Get initial result set (with joins)
        var rows: List<Map<String, Any>> = if (stmt.joins.isNotEmpty()) {
            JoinExecutor.execute(stmt.table, stmt.joins)
        } else {
            val table = Database.getTable(stmt.table)
            table.rows.map { row ->
                row.data.mapKeys { "${stmt.table}.${it.key}" }
            }
        }

        // 2. Filter (WHERE)
        if (stmt.where != null) {
            rows = rows.filter { row ->
                val colVal = row[stmt.where.column]
                // Handle case where column might not be qualified in WHERE (e.g. "id" instead of "users.id")
                // If not found, try to find it blindly if unambiguous?
                // For now, assume qualified or matches one of the keys.
                // Fallback: if key not found, look for "Table.Key" suffix logic or just require exact match
                // We'll require user to be specific or we search.
                
                val valueToCheck = colVal ?: row.entries.find { it.key.endsWith(".${stmt.where.column}") }?.value
                
                if (valueToCheck == null) false // Column not found -> fail or skipped
                else {
                    val op = stmt.where.operator
                    val target = stmt.where.value
                    compare(valueToCheck, op, target)
                }
            }
        }

        // 3. Project (SELECT columns)
        val resultCols = if (stmt.columns.contains("*")) {
             rows.firstOrNull()?.keys?.sorted() ?: emptyList() // Issue: if empty rows, we don't know cols. 
             // Ideally we should look at table schema if local, but with joins it's hard.
             // For now, if empty, return empty result set
             if (rows.isEmpty()) return QueryResult.ResultSet(emptyList(), emptyList())
             rows.first().keys.sorted()
        } else {
            stmt.columns
        }
        
        return QueryResult.ResultSet(resultCols, rows)
    }

    
    // Helper to generic comparison
    private fun compare(actual: Any, op: String, expected: Any): Boolean {
        if (actual is Int && expected is Int) {
            return when (op) {
                "=" -> actual == expected
                ">" -> actual > expected
                "<" -> actual < expected
                else -> false
            }
        }
        if (actual is String && expected is String) {
            return when (op) {
                "=" -> actual == expected
                else -> false
            }
        }
        return false // Type mismatch
    }

    private fun executeUpdate(stmt: Update): QueryResult {
        val table = Database.getTable(stmt.table)
        var count = 0
        
        // Find candidates
        // Note: Updates usually don't support JOINs in this simple DB, so single table.
        // We can use index for WHERE if simple
        
        val rowsToUpdate = if (stmt.where != null) {
             val simpleCol = stmt.where.column.substringAfter(".") // assume local col
             val index = table.indexes[simpleCol]
             if (index != null && stmt.where.operator == "=") {
                  index.get(stmt.where.value)
             } else {
                 table.rows.filter { row ->
                     val valCheck = row.data[simpleCol]
                     valCheck != null && compare(valCheck, stmt.where.operator, stmt.where.value)
                 }
             }
        } else {
            table.rows
        }

        rowsToUpdate.forEach { row ->
            // Must handle index updates!
            // Remove from old indexes
            table.indexes.forEach { (col, idx) ->
                if (stmt.sets.containsKey(col)) {
                    idx.remove(row.data[col]!!, row)
                }
            }
            
            // Update data
            stmt.sets.forEach { (col, value) ->
                row.data[col] = value
            }
            
            // Add to new indexes
            table.indexes.forEach { (col, idx) ->
                if (stmt.sets.containsKey(col)) {
                    idx.add(row.data[col]!!, row)
                }
            }
            count++
        }
        
        return QueryResult.Message("Updated $count rows.")
    }

    private fun executeDelete(stmt: Delete): QueryResult {
        val table = Database.getTable(stmt.table)
        var count = 0
        
        val rowsToDelete = if (stmt.where != null) {
             val simpleCol = stmt.where.column.substringAfter(".")
             val index = table.indexes[simpleCol]
             if (index != null && stmt.where.operator == "=") {
                  index.get(stmt.where.value).toList() // Copy list to avoid concurrent mod
             } else {
                 table.rows.filter { row ->
                     val valCheck = row.data[simpleCol]
                     valCheck != null && compare(valCheck, stmt.where.operator, stmt.where.value)
                 }
             }
        } else {
            table.rows.toList()
        }

        rowsToDelete.forEach { row ->
            // Remove from indexes
            table.indexes.forEach { (_, idx) ->
                idx.remove(row.data[idx.column]!!, row)
            }
            table.rows.remove(row)
            count++
        }
        
        return QueryResult.Message("Deleted $count rows.")
    }
}
