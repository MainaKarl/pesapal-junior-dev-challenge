package db.ast

sealed class Statement

data class CreateTable(
    val name: String,
    val columns: List<ColumnDefinition>
) : Statement()

data class ColumnDefinition(
    val name: String,
    val type: String, // INT, TEXT
    val isPrimaryKey: Boolean = false,
    val isUnique: Boolean = false
)

data class Insert(
    val table: String,
    val values: List<Any>
) : Statement()

data class Select(
    val columns: List<String>, // ["*"] or ["table.col", "col"]
    val table: String,
    val joins: List<JoinClause> = emptyList(),
    val where: WhereClause? = null
) : Statement()

data class JoinClause(
    val table: String,
    val onLeft: String, // table1.col
    val onRight: String // table2.col
)

data class Update(
    val table: String,
    val sets: Map<String, Any>, // col -> value
    val where: WhereClause? = null
) : Statement()

data class Delete(
    val table: String,
    val where: WhereClause? = null
) : Statement()

data class WhereClause(
    val column: String, // potentially qualified name "table.col"
    val operator: String, // =, >, <
    val value: Any
)
