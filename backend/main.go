package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/gin-gonic/gin"
    "notes-app/data"
	"notes-app/note"
)

// Custom middleware for simple structured logging
func LoggerMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next() // Process the request

        // Structured Log Entry
        log.Printf("method=%s path=%s status=%d latency=%s error=%v", 
            c.Request.Method,
            c.Request.URL.Path,
            c.Writer.Status(),
            time.Since(start),
            c.Errors.String(), // Log any errors attached by handlers
        )
    }
}

func main() {
    // 1. Initialize dependencies
    store := data.NewStore()
    noteHandler := note.NewHandler(store)

    // 2. Setup Gin router
    router := gin.New()
    router.Use(LoggerMiddleware()) // Apply custom logger
    router.Use(gin.Recovery())      // Recovery middleware

    // Setup CORS for frontend communication (critical for development)
    // NOTE: In production, this should be stricter.
    router.Use(func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(http.StatusOK)
            return
        }
        c.Next()
    })
    
    // 3. Define Routes
    router.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    router.GET("/notes", noteHandler.ListNotes)
    router.POST("/notes", noteHandler.CreateNote)
    router.DELETE("/notes/:id", noteHandler.DeleteNote)
    
    // 4. Run Server with Graceful Shutdown
    srv := &http.Server{
        Addr:    ":8080",
        Handler: router,
    }

    // Initial message
    log.Println("Server listening on :8080. Press Ctrl+C to stop.")

    // Initializing the server in a goroutine so that it won't block the graceful shutdown handling below
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("listen: %s\n", err)
        }
    }()

    // Wait for interrupt signal to gracefully shut down the server with a 5-second timeout.
    quit := make(chan os.Signal, 1)
    // kill (no param) default send syscall.SIGTERM
    // kill -2 is syscall.SIGINT
    // kill -9 is syscall.SIGKILL (cannot be caught)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    log.Println("Shutting down server...")

    // The context is used to inform the server it has 5 seconds to finish the request it is currently handling
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
        log.Fatal("Server forced to shutdown:", err)
    }

    log.Println("Server exited gracefully.")
}