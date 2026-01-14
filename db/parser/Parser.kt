package db.parser

import db.ast.*

class Parser(private val tokens: List<Token>) {
    private var pos = 0

    private fun current(): Token = tokens.getOrElse(pos) { tokens.last() }
    private fun advance(): Token = tokens.getOrElse(pos++) { tokens.last() }
    
    private fun match(type: TokenType, value: String? = null): Boolean {
        val token = current()
        if (token.type != type) return false
        if (value != null && !token.value.equals(value, ignoreCase = true)) return false
        advance()
        return true
    }

    private fun expect(type: TokenType, value: String? = null): Token {
        val token = current()
        if (token.type != type || (value != null && !token.value.equals(value, ignoreCase = true))) {
            throw IllegalArgumentException("Expected $type ${value ?: ""} but got ${token.type} '${token.value}' at ${token.position}")
        }
        return advance()
    }

    fun parse(): Statement {
        val token = current()
        return when {
            match(TokenType.KEYWORD, "CREATE") -> parseCreate()
            match(TokenType.KEYWORD, "INSERT") -> parseInsert()
            match(TokenType.KEYWORD, "SELECT") -> parseSelect()
            match(TokenType.KEYWORD, "UPDATE") -> parseUpdate()
            match(TokenType.KEYWORD, "DELETE") -> parseDelete()
            else -> throw IllegalArgumentException("Unknown command: ${token.value}")
        }
    }

    private fun parseCreate(): CreateTable {
        expect(TokenType.KEYWORD, "TABLE")
        val tableName = expect(TokenType.IDENTIFIER).value
        expect(TokenType.SYMBOL, "(")
        val columns = mutableListOf<ColumnDefinition>()
        while (!match(TokenType.SYMBOL, ")")) {
            val name = expect(TokenType.IDENTIFIER).value
            val type = expect(TokenType.KEYWORD).value.uppercase() // INT or TEXT
            var isPk = false
            var isUnique = false
            
            // Check constraints
            while (match(TokenType.KEYWORD, "PRIMARY")) {
                 expect(TokenType.KEYWORD, "KEY")
                 isPk = true
            }
            if (match(TokenType.KEYWORD, "UNIQUE")) {
                isUnique = true
            }

            columns.add(ColumnDefinition(name, type, isPk, isUnique))
            match(TokenType.SYMBOL, ",")
        }
        match(TokenType.SYMBOL, ";") // Optional semicolon
        return CreateTable(tableName, columns)
    }

    private fun parseInsert(): Insert {
        expect(TokenType.KEYWORD, "INTO")
        val table = expect(TokenType.IDENTIFIER).value
        expect(TokenType.KEYWORD, "VALUES")
        expect(TokenType.SYMBOL, "(")
        val values = mutableListOf<Any>()
        while (!match(TokenType.SYMBOL, ")")) {
            val token = advance()
            val value = when(token.type) {
                TokenType.NUMBER_LITERAL -> token.value.toInt()
                TokenType.STRING_LITERAL -> token.value
                else -> throw IllegalArgumentException("Expected literal")
            }
            values.add(value)
            match(TokenType.SYMBOL, ",")
        }
        match(TokenType.SYMBOL, ";")
        return Insert(table, values)
    }

    private fun parseSelect(): Select {
        val columns = mutableListOf<String>()
        if (match(TokenType.SYMBOL, "*")) {
            columns.add("*")
        } else {
            do {
                // Handle table.col
                val part1 = expect(TokenType.IDENTIFIER).value
                if (match(TokenType.SYMBOL, ".")) {
                    val part2 = expect(TokenType.IDENTIFIER).value
                    columns.add("$part1.$part2")
                } else {
                    columns.add(part1)
                }
            } while (match(TokenType.SYMBOL, ","))
        }

        expect(TokenType.KEYWORD, "FROM")
        val table = expect(TokenType.IDENTIFIER).value
        
        val joins = mutableListOf<JoinClause>()
        while (match(TokenType.KEYWORD, "JOIN")) {
            val joinTable = expect(TokenType.IDENTIFIER).value
            expect(TokenType.KEYWORD, "ON")
            val left = parseDottedIdentifier() // usually table.id
            expect(TokenType.SYMBOL, "=")
            val right = parseDottedIdentifier()
            joins.add(JoinClause(joinTable, left, right))
        }

        var where: WhereClause? = null
        if (match(TokenType.KEYWORD, "WHERE")) {
            val col = parseDottedIdentifier()
            val op = advance().value // =, >, <
            val valToken = advance()
            val value = when(valToken.type) {
                TokenType.NUMBER_LITERAL -> valToken.value.toInt()
                TokenType.STRING_LITERAL -> valToken.value
                else -> throw IllegalArgumentException("Expected literal in WHERE")
            }
            where = WhereClause(col, op, value)
        }
        
        match(TokenType.SYMBOL, ";")
        return Select(columns, table, joins, where)
    }

    private fun parseUpdate(): Update {
        val table = expect(TokenType.IDENTIFIER).value
        expect(TokenType.KEYWORD, "SET")
        val sets = mutableMapOf<String, Any>()
        
        do {
            val col = expect(TokenType.IDENTIFIER).value
            expect(TokenType.SYMBOL, "=")
            val valToken = advance()
            val value = when(valToken.type) {
                TokenType.NUMBER_LITERAL -> valToken.value.toInt()
                TokenType.STRING_LITERAL -> valToken.value
                else -> throw IllegalArgumentException("Expected literal")
            }
            sets[col] = value
        } while (match(TokenType.SYMBOL, ","))

        var where: WhereClause? = null
        if (match(TokenType.KEYWORD, "WHERE")) {
             val col = parseDottedIdentifier()
             // assuming simple where for now
            val op = advance().value
            val valToken = advance()
            val value = when(valToken.type) {
                TokenType.NUMBER_LITERAL -> valToken.value.toInt()
                TokenType.STRING_LITERAL -> valToken.value
                else -> throw IllegalArgumentException("Expected literal in WHERE")
            }
            where = WhereClause(col, op, value)
        }
        match(TokenType.SYMBOL, ";")
        return Update(table, sets, where)
    }

    private fun parseDelete(): Delete {
        expect(TokenType.KEYWORD, "FROM")
        val table = expect(TokenType.IDENTIFIER).value
        var where: WhereClause? = null
        if (match(TokenType.KEYWORD, "WHERE")) {
             val col = parseDottedIdentifier()
            val op = advance().value
            val valToken = advance()
            val value = when(valToken.type) {
                TokenType.NUMBER_LITERAL -> valToken.value.toInt()
                TokenType.STRING_LITERAL -> valToken.value
                else -> throw IllegalArgumentException("Expected literal in WHERE")
            }
            where = WhereClause(col, op, value)
        }
        match(TokenType.SYMBOL, ";")
        return Delete(table, where)
    }

    private fun parseDottedIdentifier(): String {
        val p1 = expect(TokenType.IDENTIFIER).value
        if (match(TokenType.SYMBOL, ".")) {
            val p2 = expect(TokenType.IDENTIFIER).value
            return "$p1.$p2"
        }
        return p1
    }
}
