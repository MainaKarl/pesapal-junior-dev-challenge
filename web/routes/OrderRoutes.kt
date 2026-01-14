package web.routes

import io.ktor.server.application.*
import io.ktor.server.request.*
import io.ktor.server.response.*
import io.ktor.server.routing.*
import io.ktor.http.*
import db.executor.QueryExecutor
import db.executor.QueryResult
import db.ast.*
import web.models.*
import java.util.concurrent.atomic.AtomicInteger

// Simple ID generator for orders since our DB doesn't support AUTO_INCREMENT yet
val orderIdGen = AtomicInteger(1)
val orderItemIdGen = AtomicInteger(1)

fun Application.registerOrderRoutes() {
    routing {
        route("/orders") {
            post {
                val req = call.receive<OrderRequest>()
                val newOrderId = orderIdGen.getAndIncrement()
                
                // 1. Create Order
                val orderResult = QueryExecutor.execute(Insert("orders", listOf(newOrderId, req.userId)))
                if (orderResult is QueryResult.Error) {
                    call.respond(HttpStatusCode.BadRequest, orderResult.message)
                    return@post
                }
                
                // 2. Create Order Items (Transaction support is non-goal, so just do it)
                for (item in req.items) {
                    // Check stock first?
                    // Fetch product to check price/stock?
                    val productRes = QueryExecutor.execute(Select(listOf("stock"), "products", where = WhereClause("id", "=", item.productId)))
                    if (productRes is QueryResult.ResultSet && productRes.rows.isNotEmpty()) {
                        val stock = (productRes.rows[0]["stock"] ?: productRes.rows[0]["products.stock"]).toString().toInt()
                        if (stock >= item.quantity) {
                            // Update Stock
                            QueryExecutor.execute(Update(
                                "products", 
                                mapOf("stock" to (stock - item.quantity)),
                                WhereClause("id", "=", item.productId)
                            ))
                            // Insert Item
                            QueryExecutor.execute(Insert("order_items", listOf(
                                orderItemIdGen.getAndIncrement(),
                                newOrderId,
                                item.productId,
                                item.quantity
                            )))
                        } else {
                            // Warning: Stock insufficient, skipping item (in real app, rollback or error)
                            println("Insufficient stock for product ${item.productId}")
                        }
                    }
                }

                call.respond(HttpStatusCode.Created, OrderResponse(newOrderId, "CREATED"))
            }

            // Get Orders with Join (Demonstration)
            get("/{id}") {
                val id = call.parameters["id"]?.toIntOrNull()
                if (id == null) {
                    call.respond(HttpStatusCode.BadRequest)
                    return@get
                }
                
                // SELECT orders.id, users.name, products.name, order_items.quantity
                // FROM orders
                // JOIN users ON orders.user_id = users.id
                // JOIN order_items ON orders.id = order_items.order_id
                // JOIN products ON products.id = order_items.product_id
                // WHERE orders.id = :id
                
                val result = QueryExecutor.execute(Select(
                    columns = listOf("orders.id", "users.name", "products.name", "order_items.quantity"),
                    table = "orders",
                    joins = listOf(
                        JoinClause("users", "orders.user_id", "users.id"),
                        JoinClause("order_items", "orders.id", "order_items.order_id"),
                        JoinClause("products", "products.id", "order_items.product_id")
                    ),
                    where = WhereClause("orders.id", "=", id)
                ))
                
                 when (result) {
                    is QueryResult.ResultSet -> {
                        // Return raw list for simplicity
                        call.respond(result.rows.map { it.toString() }) // Or proper DTO
                    }
                    is QueryResult.Error -> call.respond(HttpStatusCode.InternalServerError, result.message)
                    else -> call.respond(HttpStatusCode.InternalServerError)
                }
            }
        }
    }
}
