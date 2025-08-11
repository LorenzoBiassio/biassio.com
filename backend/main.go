package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"portfolio/backend/api"
	"portfolio/backend/database"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Open the SQLite database.
	db, err := sql.Open("sqlite3", "./portfolio.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Ping the database to ensure the connection is established.
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	fmt.Println("Database connection established successfully.")

	// Initialize the database schema.
	database.InitializeDatabase(db)

	// Seed the database with initial data for development.
	database.SeedDatabase(db)

	// Create the API server instance.
	server := &api.Server{
		DB: db,
	}

	// Create a new Chi router.
	r := chi.NewRouter()

	// Setup middleware.
	r.Use(middleware.Logger)    // Log API requests.
	r.Use(middleware.Recoverer) // Recover from panics without crashing.
	r.Use(api.Cors())           // Handle CORS.

	// Define API routes.
	r.Route("/api", func(r chi.Router) {
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", server.GetAllProjects)
			r.Get("/{id}", server.GetProjectByID)
		})
		r.Route("/demos", func(r chi.Router) {
			r.Get("/", server.GetAllDemos)
			r.Get("/{id}", server.GetDemoByID)
		})
		r.Post("/contact", server.HandleContact)
	})

	// Start the server.
	port := ":8080"
	fmt.Printf("Server starting on port %s\n", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
