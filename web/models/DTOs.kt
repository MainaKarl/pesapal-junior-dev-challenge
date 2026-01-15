package web.models

import kotlinx.serialization.Serializable

@Serializable
data class ProductDTO(
    val id: Int,
    val name: String,
    val price: Int,
    val stock: Int
)

@Serializable
data class OrderRequest(
    val userId: Int,
    val items: List<OrderItemRequest>
)

@Serializable
data class OrderItemRequest(
    val productId: Int,
    val quantity: Int
)

@Serializable
data class OrderResponse(
    val orderId: Int,
    val status: String
)

@Serializable
data class OrderSummaryDTO(
    val id: Int,
    val customer: String
)

@Serializable
data class SqlResult(
    val type: String,
    val message: String? = null,
    val data: List<Map<String, String>>? = null
)
