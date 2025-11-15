package main

import (
	"context"
	"log"
	"net/http"
	"news/api"
	"news/db"
	"os"

	"github.com/jackc/pgx/v5"
)

// corsMiddleware adds CORS headers to allow all origins
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	conn, err := pgx.Connect(context.Background(), os.Getenv("DB_URL"))
	if err != nil {
		log.Fatal(err)
	}

	q := db.New(conn)
	server := api.NewServer(q)
	addr := "0.0.0.0:8080"

	// Create handler with CORS middleware
	handler := api.HandlerWithOptions(
		api.NewStrictHandler(&server, []api.StrictMiddlewareFunc{}),
		api.StdHTTPServerOptions{
			Middlewares: []api.MiddlewareFunc{corsMiddleware},
		},
	)

	s := &http.Server{
		Handler: handler,
		Addr:    addr,
	}
	log.Println("Listening on", addr)
	log.Fatal(s.ListenAndServe())
}
