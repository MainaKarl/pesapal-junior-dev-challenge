package db.storage

import db.ast.ColumnDefinition
import db.index.HashIndex

class Table(
    val name: String,
    val columns: List<ColumnDefinition>
) {
    val rows = mutableListOf<Row>()
    val indexes = mutableMapOf<String, HashIndex>()

    init {
        // Create indexes for PK and Unique columns
        columns.filter { it.isPrimaryKey || it.isUnique }.forEach {
            indexes[it.name] = HashIndex(it.name)
        }
    }

    fun insert(values: List<Any>) {
        if (values.size != columns.size) {
            throw IllegalArgumentException("Column count mismatch. Expected ${columns.size}, got ${values.size}")
        }

        // Validate types and constraints
        val rowData = mutableMapOf<String, Any>()
        for (i in columns.indices) {
            val col = columns[i]
            val value = values[i]
            
            // Type check (basic)
            if (col.type == "INT" && value !is Int) throw IllegalArgumentException("Type mismatch for ${col.name}: expected INT")
            if (col.type == "TEXT" && value !is String) throw IllegalArgumentException("Type mismatch for ${col.name}: expected TEXT")
            
            // Unique Constraint check
            if (col.isPrimaryKey || col.isUnique) {
                 val index = indexes[col.name]!!
                 if (index.get(value).isNotEmpty()) {
                     throw IllegalArgumentException("Unique constraint violation on ${col.name}: $value already exists")
                 }
            }
            rowData[col.name] = value
        }

        val row = Row(rowData)
        rows.add(row)
        
        // Update indexes
        indexes.forEach { (colName, index) ->
            index.add(rowData[colName]!!, row)
        }
    }
    
    // Helper to find column definition
    fun getColumn(name: String): ColumnDefinition? = columns.find { it.name == name }
}
