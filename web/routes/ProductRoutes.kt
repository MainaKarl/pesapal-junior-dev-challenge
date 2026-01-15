package web.routes

import io.ktor.server.application.*
import io.ktor.server.request.*
import io.ktor.server.response.*
import io.ktor.server.routing.*
import io.ktor.http.*
import db.executor.QueryExecutor
import db.executor.QueryResult
import db.ast.*
import web.models.ProductDTO

fun Application.registerProductRoutes() {
    routing {
        route("/products") {
            // List products
            get {
                val result = QueryExecutor.execute(Select(listOf("*"), "products"))
                when (result) {
                    is QueryResult.ResultSet -> {
                        try {
                            val products = result.rows.map { row ->
                                // Debug logging
                                // println("Mapping row keys: ${row.keys}")
                                ProductDTO(
                                    id = (row["id"] ?: row["products.id"]).toString().toInt(),
                                    name = (row["name"] ?: row["products.name"]).toString(),
                                    price = (row["price"] ?: row["products.price"]).toString().toInt(),
                                    stock = (row["stock"] ?: row["products.stock"]).toString().toInt()
                                )
                            }
                            call.respond(products)
                        } catch (e: Exception) {
                            println("Error mapping products: ${e.message}")
                            e.printStackTrace()
                            call.respond(HttpStatusCode.InternalServerError, "Mapping Error: ${e.message}")
                        }
                    }
                    is QueryResult.Error -> call.respond(HttpStatusCode.InternalServerError, result.message)
                    else -> call.respond(HttpStatusCode.InternalServerError, "Unexpected result type")
                }
            }

            // Get single product
            get("/{id}") {
                val id = call.parameters["id"]?.toIntOrNull()
                if (id == null) {
                    call.respond(HttpStatusCode.BadRequest, "Invalid ID")
                    return@get
                }
                
                val result = QueryExecutor.execute(Select(listOf("*"), "products", where = WhereClause("id", "=", id)))
                when(result) {
                    is QueryResult.ResultSet -> {
                        if (result.rows.isEmpty()) {
                            call.respond(HttpStatusCode.NotFound, "Product not found")
                        } else {
                            try {
                                val row = result.rows.first()
                                val product = ProductDTO(
                                    id = (row["id"] ?: row["products.id"]).toString().toInt(),
                                    name = (row["name"] ?: row["products.name"]).toString(),
                                    price = (row["price"] ?: row["products.price"]).toString().toInt(),
                                    stock = (row["stock"] ?: row["products.stock"]).toString().toInt()
                                )
                                call.respond(product)
                            } catch (e: Exception) {
                                call.respond(HttpStatusCode.InternalServerError, "Mapping Error: ${e.message}")
                            }
                        }
                    }
                    is QueryResult.Error -> call.respond(HttpStatusCode.InternalServerError, result.message)
                    else -> call.respond(HttpStatusCode.InternalServerError)
                }
            }

            // Create product
            post {
                val dto = call.receive<ProductDTO>()
                val result = QueryExecutor.execute(Insert("products", listOf(dto.id, dto.name, dto.price, dto.stock)))
                when(result) {
                    is QueryResult.Message -> call.respond(HttpStatusCode.Created, result.text)
                    is QueryResult.Error -> call.respond(HttpStatusCode.BadRequest, result.message)
                    else -> call.respond(HttpStatusCode.InternalServerError)
                }
            }

            // Update product
            put("/{id}") {
                val id = call.parameters["id"]?.toIntOrNull()
                if (id == null) {
                    call.respond(HttpStatusCode.BadRequest, "Invalid ID")
                    return@put
                }
                
                // We'll read the body as map to support partial updates? 
                // Or just use ProductDTO and update all fields except ID
                
                try {
                    val dto = call.receive<ProductDTO>()
                    // Assuming full update for simplicity
                    val result = QueryExecutor.execute(Update(
                        "products",
                        mapOf(
                            "name" to dto.name,
                            "price" to dto.price,
                            "stock" to dto.stock
                        ),
                        WhereClause("id", "=", id)
                    ))
                    
                    when(result) {
                        is QueryResult.Message -> call.respond(HttpStatusCode.OK, result.text)
                        is QueryResult.Error -> call.respond(HttpStatusCode.InternalServerError, result.message)
                        else -> call.respond(HttpStatusCode.InternalServerError)
                    }
                } catch(e: Exception) {
                    call.respond(HttpStatusCode.BadRequest, "Invalid Body")
                }
            }

            // Delete product
            delete("/{id}") {
                val id = call.parameters["id"]?.toIntOrNull()
                if (id == null) {
                    call.respond(HttpStatusCode.BadRequest, "Invalid ID")
                    return@delete
                }
                
                val result = QueryExecutor.execute(Delete("products", WhereClause("id", "=", id)))
                when(result) {
                    is QueryResult.Message -> call.respond(HttpStatusCode.OK, result.text)
                    is QueryResult.Error -> call.respond(HttpStatusCode.InternalServerError, result.message)
                    else -> call.respond(HttpStatusCode.InternalServerError)
                }
            }
        }
    }
}
