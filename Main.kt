import db.repl.Repl
import web.Server
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.Dispatchers

fun main() = runBlocking {
    // Start Web Server in a separate coroutine
    val serverJob = launch(Dispatchers.IO) {
        Server.start()
    }
    
    // Start REPL in the main thread (blocking)
    println("Starting MiniShop REPL...")
    println("Type 'exit' to quit.")
    Repl.run()
    
    // Cancel server when REPL exits
    serverJob.cancel()
    println("Exiting MiniShop.")
}
