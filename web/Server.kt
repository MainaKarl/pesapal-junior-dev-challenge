package web

import io.ktor.server.application.*
import io.ktor.server.engine.*
import io.ktor.server.netty.*
import io.ktor.server.http.content.*
import io.ktor.server.plugins.contentnegotiation.*
import io.ktor.serialization.kotlinx.json.*
import io.ktor.server.routing.*
import io.ktor.server.response.*
import kotlinx.serialization.json.Json
import web.routes.registerProductRoutes
import web.routes.registerOrderRoutes
import db.executor.QueryExecutor
import db.ast.CreateTable
import db.ast.ColumnDefinition
import java.io.File

object Server {
    fun start() {
        // Initialize DB Schema
        initSchema()
        
        embeddedServer(Netty, port = 8080) {
            install(ContentNegotiation) {
                json(Json {
                    prettyPrint = true
                    isLenient = true
                })
            }
            
            registerProductRoutes()
            registerOrderRoutes()

            routing {
                staticFiles("/", File("web/static")) {
                    default("index.html")
                }
            }
            
            println("Server running on http://localhost:8080")
        }.start(wait = true)
    }

    private fun initSchema() {
        try {
            // Products Table
            QueryExecutor.execute(CreateTable("products", listOf(
                ColumnDefinition("id", "INT", isPrimaryKey = true),
                ColumnDefinition("name", "TEXT"),
                ColumnDefinition("price", "INT"),
                ColumnDefinition("stock", "INT")
            )))
            
            // Users Table
            QueryExecutor.execute(CreateTable("users", listOf(
                ColumnDefinition("id", "INT", isPrimaryKey = true),
                ColumnDefinition("email", "TEXT", isUnique = true),
                ColumnDefinition("name", "TEXT")
            )))

            // Orders Table
            QueryExecutor.execute(CreateTable("orders", listOf(
                ColumnDefinition("id", "INT", isPrimaryKey = true),
                ColumnDefinition("user_id", "INT")
            )))

            // Order Items
            QueryExecutor.execute(CreateTable("order_items", listOf(
                ColumnDefinition("id", "INT", isPrimaryKey = true),
                ColumnDefinition("order_id", "INT"),
                ColumnDefinition("product_id", "INT"),
                ColumnDefinition("quantity", "INT")
            )))
            
            // Seed some data
            val seedSql = """
                INSERT INTO products VALUES (1, 'Keyboard', 2500, 10);
                INSERT INTO products VALUES (2, 'Mouse', 1200, 20);
                INSERT INTO users VALUES (1, 'alice@example.com', 'Alice');
            """.trimIndent()
            
            // We need to parse seed strings or manually call Insert AST
            // Let's use parser for convenience here
            // But we don't have the Parser accessible easily as a static helper? 
            // We can instantiate it.
            
            val lexer = db.parser.Lexer(seedSql.replace("\n", " "))
            val tokens = lexer.tokenize()
            val parser = db.parser.Parser(tokens)
            // Parse multiple? Parser only parses one statement.
            // Split by ';'
            
            seedSql.split(";").filter { it.isNotBlank() }.forEach { sql ->
                val l = db.parser.Lexer(sql + ";")
                val t = l.tokenize()
                val p = db.parser.Parser(t)
                QueryExecutor.execute(p.parse())
            }
            
        } catch (e: Exception) {
            println("Schema Initialization Warning: ${e.message} (Is it already created?)")
        }
    }
}
