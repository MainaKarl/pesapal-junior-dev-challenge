package db.executor

import db.ast.JoinClause
import db.storage.Database
import db.storage.Row
import db.storage.Table

object JoinExecutor {
    // Result is a list of rows, where each row is a map "table.column" -> value
    fun execute(baseTableName: String, joins: List<JoinClause>): List<Map<String, Any>> {
        val baseTable = Database.getTable(baseTableName)
        var resultSet: List<Map<String, Any>> = baseTable.rows.map { row ->
            row.data.mapKeys { "${baseTableName}.${it.key}" }
        }

        for (join in joins) {
            val joinTable = Database.getTable(join.table)
            val newResultSet = mutableListOf<Map<String, Any>>()

            for (existingRow in resultSet) {
                // Resolve join keys
                // onLeft might be "users.id", onRight might be "orders.user_id"
                val leftValue = existingRow[join.onLeft] ?: continue // Should not happen if query is valid

                // Find matching rows in joinTable
                // Optimization: Check if onRight targets an indexed column in joinTable
                val rightColSimpleName = join.onRight.substringAfter(".")
                val index = joinTable.indexes[rightColSimpleName]
                
                val matchingRows = if (index != null) {
                    index.get(leftValue)
                } else {
                    // Full scan
                    joinTable.rows.filter { row ->
                        row.data[rightColSimpleName] == leftValue
                    }
                }

                for (match in matchingRows) {
                    val merged = existingRow.toMutableMap()
                    match.data.forEach { (k, v) ->
                        merged["${join.table}.$k"] = v
                    }
                    newResultSet.add(merged)
                }
            }
            resultSet = newResultSet
        }

        return resultSet
    }
}
