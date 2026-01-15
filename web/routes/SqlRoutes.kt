package web.routes

import io.ktor.server.application.*
import io.ktor.server.request.*
import io.ktor.server.response.*
import io.ktor.server.routing.*
import io.ktor.http.*
import db.executor.QueryExecutor
import db.executor.QueryResult
import db.parser.Lexer
import db.parser.Parser
import web.models.SqlResult

fun Application.registerSqlRoutes() {
    routing {
        post("/sql") {
            try {
                val sql = call.receiveText()
                if (sql.isBlank()) {
                    call.respond(HttpStatusCode.BadRequest, SqlResult("Error", message = "Empty SQL query"))
                    return@post
                }

                // Parser expects a semicolon at the end usually
                val sqlToParse = if (sql.trim().endsWith(";")) sql else "$sql;"
                
                val lexer = Lexer(sqlToParse)
                val tokens = lexer.tokenize()
                val parser = Parser(tokens)
                val statement = parser.parse()
                
                val result = QueryExecutor.execute(statement)
                
                when (result) {
                    is QueryResult.ResultSet -> {
                         val safeRows = result.rows.map { row ->
                             row.mapValues { it.value.toString() }
                         }
                         call.respond(SqlResult("ResultSet", data = safeRows))
                    }
                    is QueryResult.Message -> {
                        call.respond(SqlResult("Success", message = result.text))
                    }
                    is QueryResult.Error -> {
                        call.respond(HttpStatusCode.BadRequest, SqlResult("Error", message = result.message))
                    }
                }
            } catch (e: Exception) {
                e.printStackTrace()
                call.respond(HttpStatusCode.InternalServerError, SqlResult("Error", message = "Execution Error: ${e.message}"))
            }
        }
    }
}
