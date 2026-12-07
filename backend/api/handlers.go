package api

import (
	"encoding/json"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"portfolio/backend/database"
	"portfolio/backend/manifest"
	"portfolio/backend/models"
	"strings"

	"github.com/go-chi/chi/v5"
)

func init() {
	// Ensure .wasm files are served with the standard MIME type on every OS.
	_ = mime.AddExtensionType(".wasm", "application/wasm")
}

// Server wires HTTP handlers to the manifest store, SQLite manager, and static directories.
type Server struct {
	Manifest  *manifest.Store
	DB        *database.Manager
	DemosDir  string
	StaticDir string
}

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload any) {
	response, err := json.Marshal(payload)
	if err != nil {
		log.Printf("Failed to marshal JSON response: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"internal server error"}`))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(response)
}

func (s *Server) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) GetSite(w http.ResponseWriter, _ *http.Request) {
	respondWithJSON(w, http.StatusOK, s.Manifest.Site())
}

func (s *Server) GetAllProjects(w http.ResponseWriter, _ *http.Request) {
	respondWithJSON(w, http.StatusOK, s.Manifest.Projects())
}

func (s *Server) GetProjectBySlug(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	project, ok := s.Manifest.ProjectBySlug(slug)
	if !ok {
		respondWithError(w, http.StatusNotFound, "Project not found")
		return
	}
	respondWithJSON(w, http.StatusOK, project)
}

func (s *Server) GetAllRedirects(w http.ResponseWriter, _ *http.Request) {
	respondWithJSON(w, http.StatusOK, s.Manifest.Redirects())
}

func (s *Server) HandleRedirect(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	redir, ok := s.Manifest.RedirectBySlug(slug)
	if !ok {
		http.NotFound(w, r)
		return
	}

	if redir.Track && s.DB != nil {
		if err := s.DB.RecordRedirectHit(r.Context(), redir.Slug); err != nil {
			log.Printf("Failed to record hit for redirect %q: %v", redir.Slug, err)
		}
	}

	http.Redirect(w, r, redir.Target, redir.Status)
}

// ServeDemoAsset serves static/WASM/WebGPU bundles from DEMOS_DIR/<asset_dir>
// at /play/{slug}/*, applying COOP/COEP headers only when required by the manifest.
func (s *Server) ServeDemoAsset(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	project, ok := s.Manifest.ProjectBySlug(slug)
	if !ok || project.Demo == nil || project.Demo.Kind == models.DemoKindExternal {
		http.NotFound(w, r)
		return
	}

	basePath := "/play/" + slug
	if r.URL.Path == basePath {
		http.Redirect(w, r, basePath+"/", http.StatusMovedPermanently)
		return
	}

	if project.Demo.CrossOriginIsolated {
		setCrossOriginIsolationHeaders(w)
	}

	demoRoot := filepath.Join(s.DemosDir, filepath.FromSlash(project.Demo.AssetDir))
	fileServer := http.StripPrefix(basePath, http.FileServer(http.Dir(demoRoot)))
	fileServer.ServeHTTP(w, r)
}

func (s *Server) HandleContact(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10) // 16 KB limit

	var payload models.ContactFormPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	name := strings.TrimSpace(payload.Name)
	email := strings.TrimSpace(payload.Email)
	message := strings.TrimSpace(payload.Message)

	if name == "" || email == "" || message == "" {
		respondWithError(w, http.StatusBadRequest, "Name, email, and message are required")
		return
	}
	if !strings.Contains(email, "@") || len(name) > 120 || len(email) > 254 || len(message) > 5000 {
		respondWithError(w, http.StatusBadRequest, "Invalid field format or length")
		return
	}

	if s.DB != nil {
		if err := s.DB.SaveContactMessage(r.Context(), name, email, message); err != nil {
			log.Printf("Failed to save contact message: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to save contact submission")
			return
		}
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Contact form submitted successfully"})
}

// SPAHandler serves the built SvelteKit static assets when present and falls back
// to index.html for client-side routes.
func (s *Server) SPAHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.StaticDir == "" {
			http.NotFound(w, r)
			return
		}

		indexPath := filepath.Join(s.StaticDir, "index.html")
		if _, err := os.Stat(indexPath); err != nil {
			http.NotFound(w, r)
			return
		}

		reqPath := strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), string(filepath.Separator))
		if reqPath != "" && reqPath != "." {
			candidate := filepath.Join(s.StaticDir, reqPath)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				http.ServeFile(w, r, candidate)
				return
			}
		}

		http.ServeFile(w, r, indexPath)
	})
}
