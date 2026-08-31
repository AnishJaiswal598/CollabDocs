package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"collabDocs/controllers"
	"collabDocs/middleware"
	"collabDocs/models"
)

func enableCORS(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

        w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
        w.Header().Set("Access-Control-Allow-Credentials", "true")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

        if r.Method == http.MethodOptions {
            w.WriteHeader(http.StatusNoContent)
            return
        }

        next.ServeHTTP(w, r)
    })
}


func main() {
    ctx := context.Background()

    db, err := openDB(ctx)
    if err != nil {
        fmt.Println("Error opening database:", err)
        os.Exit(1)
    }
    defer db.Close()

    // expose client to models package
    models.SetClient(db)

    // create and expose hub to controllers
    hub := controllers.NewHub()
    controllers.SetGlobalHub(hub)

    // register controller routes
    http.HandleFunc("/auth/register", controllers.RegisterHandler) // works
    http.HandleFunc("/auth/login", controllers.LoginHandler) // works
    http.HandleFunc("/auth/refresh", controllers.RefreshHandler) // works

    http.HandleFunc("/auth/google", func(w http.ResponseWriter, r *http.Request) { // works
        if r.Method == http.MethodGet {
            controllers.StartGoogleAuthHandler(w, r)
            return
        }
        if r.Method == http.MethodPost {
            // existing client-side Google token handler (id_token based) preserved
            // currently client-side token flow not moved; for compatibility use the callback handler
            controllers.AuthUserHandler(w, r)
            return
        }
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    })
    http.HandleFunc("/auth/google/callback", controllers.GoogleAuthCallbackHandler) // works
    http.HandleFunc("/auth/user", controllers.AuthUserHandler) //works
    http.HandleFunc("/auth/logout", middleware.AuthOrSessionMiddleware(controllers.LogoutHandler)) // works

    http.HandleFunc("/me/docs", middleware.AuthOrSessionMiddleware(controllers.MeDocsHandler))
    http.HandleFunc("/createRoom", middleware.AuthOrSessionMiddleware(controllers.CreateRoomHandler))
    http.HandleFunc("/ws", middleware.AuthOrSessionMiddleware(hub.WSHandler()))

    // API docs
    http.HandleFunc("/openapi.yaml", controllers.ServeOpenAPISpec) //works
    http.HandleFunc("/docs", controllers.ServeSwaggerUI) //works

    fmt.Println("Server started on :8080")
    handler := enableCORS(http.DefaultServeMux)
    if err := http.ListenAndServe(":8080", handler); err != nil {
        fmt.Println("Error starting server:", err)
    }
}
