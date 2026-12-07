package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"portfolio/backend/api"
	"portfolio/backend/database"
	"portfolio/backend/manifest"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	host := envOrDefault("HOST", "")
	port := envOrDefault("PORT", "8080")
	manifestPath := envOrDefault("MANIFEST_PATH", "../content/manifest.json")
	demosDir := envOrDefault("DEMOS_DIR", "../demos")
	dataDir := envOrDefault("DATA_DIR", "./data")
	staticDir := envOrDefault("STATIC_DIR", "../frontend/build")
	allowedOrigins := parseCSVEnv("ALLOWED_ORIGINS", []string{
		"http://localhost:5173",
		"http://127.0.0.1:5173",
	})

	manifestStore, err := manifest.Load(manifestPath)
	if err != nil {
		log.Fatalf("Failed to load manifest: %v", err)
	}
	log.Printf(
		"Loaded manifest (%d projects, %d redirects) from %s",
		len(manifestStore.Projects()),
		len(manifestStore.Redirects()),
		manifestPath,
	)

	dbManager, err := database.NewManager(dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize database manager: %v", err)
	}
	defer func() {
		if err := dbManager.Close(); err != nil {
			log.Printf("Error closing databases: %v", err)
		}
	}()

	server := &api.Server{
		Manifest:  manifestStore,
		DB:        dbManager,
		DemosDir:  demosDir,
		StaticDir: staticDir,
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(api.Cors(allowedOrigins))

	r.Get("/healthz", server.HealthCheck)
	r.Get("/go/{slug}", server.HandleRedirect)
	r.Get("/play/{slug}", server.ServeDemoAsset)
	r.Get("/play/{slug}/*", server.ServeDemoAsset)

	r.Route("/api", func(r chi.Router) {
		r.Get("/site", server.GetSite)
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", server.GetAllProjects)
			r.Get("/{slug}", server.GetProjectBySlug)
		})
		r.Get("/redirects", server.GetAllRedirects)
		r.Post("/contact", server.HandleContact)
	})

	// Serve the built SvelteKit SPA for all non-API routes when STATIC_DIR exists.
	r.NotFound(server.SPAHandler().ServeHTTP)

	addr := host + ":" + port
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("Server listening on http://%s", addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func parseCSVEnv(key string, fallback []string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
