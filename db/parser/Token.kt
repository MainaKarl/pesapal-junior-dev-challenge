package db.parser

enum class TokenType {
    KEYWORD, // SELECT, FROM, WHERE, etc.
    IDENTIFIER, // table_name, column_name
    STRING_LITERAL, // 'hello'
    NUMBER_LITERAL, // 123
    SYMBOL, // *, =, (, ), ,, ;, .
    EOF
}

data class Token(
    val type: TokenType,
    val value: String,
    val position: Int
)
