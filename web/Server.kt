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
            // Seed data from file
            val seedFile = File("db/seed.sql")
            if (seedFile.exists()) {
                val seedSql = seedFile.readText()
                println("Seeding database from db/seed.sql...")
                
                seedSql.split(";").filter { it.isNotBlank() }.forEach { sql ->
                    try {
                        val cleanSql = sql.trim()
                        if (cleanSql.isNotEmpty() && !cleanSql.startsWith("--")) {
                             val l = db.parser.Lexer(cleanSql + ";") // Append ; back for parser
                             val t = l.tokenize()
                             val p = db.parser.Parser(t)
                             QueryExecutor.execute(p.parse())
                        }
                    } catch (e: Exception) {
                        // Ignore unique constraint errors on restart or comments
                        if (!e.message.toString().contains("already exists")) {
                             println("Seed Warning: ${e.message}")
                        }
                    }
                }
            } else {
                println("No seed file found at db/seed.sql")
            }
            
        } catch (e: Exception) {
            println("Schema Initialization Warning: ${e.message} (Is it already created?)")
        }
    }
}
