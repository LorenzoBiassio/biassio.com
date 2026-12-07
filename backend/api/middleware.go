package api

import (
	"net/http"

	"github.com/go-chi/cors"
)

// Cors returns a CORS handler restricted to configured origins.
func Cors(allowedOrigins []string) func(http.Handler) http.Handler {
	return cors.New(cors.Options{
		AllowedOrigins:   allowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type"},
		AllowCredentials: false,
		MaxAge:           300,
	}).Handler
}

// setCrossOriginIsolationHeaders enables SharedArrayBuffer and WASM threads
// for demo routes that opt into cross_origin_isolated in the manifest.
func setCrossOriginIsolationHeaders(w http.ResponseWriter) {
	w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
	w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
}
