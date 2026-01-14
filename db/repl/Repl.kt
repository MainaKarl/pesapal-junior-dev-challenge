package db.repl

import db.parser.Lexer
import db.parser.Parser
import db.executor.QueryExecutor
import db.parser.TokenType

object Repl {
    fun run() {
        while (true) {
            print("db> ")
            val input = readlnOrNull() ?: break
            if (input.trim().equals("exit", ignoreCase = true)) break
            if (input.isBlank()) continue

            try {
                val lexer = Lexer(input)
                val tokens = lexer.tokenize()
                
                // Debug: println(tokens)
                
                val parser = Parser(tokens)
                val statement = parser.parse()
                
                val result = QueryExecutor.execute(statement)
                println(result)
                
            } catch (e: Exception) {
                println("Error: ${e.message}")
            }
        }
    }
}
