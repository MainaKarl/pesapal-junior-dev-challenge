package db.parser

class Lexer(private val input: String) {
    private var pos = 0

    private val keywords = setOf(
        "CREATE", "TABLE", "INT", "TEXT", "PRIMARY", "KEY", "UNIQUE",
        "INSERT", "INTO", "VALUES",
        "SELECT", "FROM", "WHERE", "JOIN", "ON",
        "UPDATE", "SET",
        "DELETE"
    )

    fun tokenize(): List<Token> {
        val tokens = mutableListOf<Token>()
        while (pos < input.length) {
            val char = input[pos]
            when {
                char.isWhitespace() -> pos++
                char.isLetter() -> tokens.add(readIdentifierOrKeyword())
                char.isDigit() -> tokens.add(readNumber())
                char == '\'' -> tokens.add(readString())
                char == '*' || char == '=' || char == '(' || char == ')' || char == ',' || char == ';' || char == '.' -> {
                    tokens.add(Token(TokenType.SYMBOL, char.toString(), pos))
                    pos++
                }
                else -> throw IllegalArgumentException("Unexpected character: $char at position $pos")
            }
        }
        tokens.add(Token(TokenType.EOF, "", pos))
        return tokens
    }

    private fun readIdentifierOrKeyword(): Token {
        val start = pos
        while (pos < input.length && (input[pos].isLetterOrDigit() || input[pos] == '_')) {
            pos++
        }
        val text = input.substring(start, pos)
        val type = if (keywords.contains(text.uppercase())) TokenType.KEYWORD else TokenType.IDENTIFIER
        return Token(type, text, start)
    }

    private fun readNumber(): Token {
        val start = pos
        while (pos < input.length && input[pos].isDigit()) {
            pos++
        }
        return Token(TokenType.NUMBER_LITERAL, input.substring(start, pos), start)
    }

    private fun readString(): Token {
        pos++ // skip opening quote
        val start = pos
        while (pos < input.length && input[pos] != '\'') {
            pos++
        }
        if (pos >= input.length) throw IllegalArgumentException("Unterminated string literal")
        val text = input.substring(start, pos)
        pos++ // skip closing quote
        return Token(TokenType.STRING_LITERAL, text, start - 1)
    }
}
