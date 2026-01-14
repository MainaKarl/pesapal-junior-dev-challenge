package db.index

import db.storage.Row

class HashIndex(val column: String) {
    private val index = mutableMapOf<Any, MutableList<Row>>()

    fun add(value: Any, row: Row) {
        index.computeIfAbsent(value) { mutableListOf() }.add(row)
    }

    fun remove(value: Any, row: Row) {
        index[value]?.remove(row)
        if (index[value]?.isEmpty() == true) {
            index.remove(value)
        }
    }

    fun get(value: Any): List<Row> {
        return index[value] ?: emptyList()
    }
    
    fun clear() {
        index.clear()
    }
}
