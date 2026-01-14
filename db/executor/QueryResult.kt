package db.executor

sealed class QueryResult {
    data class Message(val text: String) : QueryResult()
    data class ResultSet(val columns: List<String>, val rows: List<Map<String, Any>>) : QueryResult()
    data class Error(val message: String) : QueryResult()
    
    override fun toString(): String {
        return when(this) {
            is Message -> text
            is Error -> "Error: $message"
            is ResultSet -> {
                if (rows.isEmpty()) return "No results."
                val sb = StringBuilder()
                sb.append(columns.joinToString(" | ")).append("\n")
                sb.append("-".repeat(sb.length)).append("\n")
                rows.forEach { row ->
                    val values = columns.map { col -> 
                         row[col] ?: row.entries.find { it.key.endsWith(".$col") }?.value ?: "NULL"
                    }
                    sb.append(values.joinToString(" | ")).append("\n")
                }
                sb.toString().trim()
            }
        }
    }
}
