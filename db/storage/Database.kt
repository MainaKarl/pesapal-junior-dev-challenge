package db.storage

object Database {
    val tables = mutableMapOf<String, Table>()
    
    fun createTable(table: Table) {
        if (tables.containsKey(table.name)) {
            throw IllegalArgumentException("Table ${table.name} already exists")
        }
        tables[table.name] = table
    }

    fun getTable(name: String): Table {
        return tables[name] ?: throw IllegalArgumentException("Table $name not found")
    }
    
    fun clear() {
        tables.clear()
    }
}
