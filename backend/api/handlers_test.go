package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"portfolio/backend/database"
	"portfolio/backend/manifest"
	"portfolio/backend/models"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func setupTestRouter(t *testing.T) (*chi.Mux, *database.Manager) {
	t.Helper()

	tmp := t.TempDir()
	demosDir := filepath.Join(tmp, "demos")
	staticDir := filepath.Join(tmp, "static")
	dataDir := filepath.Join(tmp, "data")

	if err := os.MkdirAll(filepath.Join(demosDir, "basic"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(demosDir, "wasm-mt"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(staticDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(demosDir, "basic", "index.html"), []byte("<h1>Basic</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demosDir, "wasm-mt", "index.html"), []byte("<h1>WASM</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demosDir, "wasm-mt", "app.wasm"), []byte{0x00, 0x61, 0x73, 0x6d}, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<!doctype html><div id='spa'></div>"), 0o644); err != nil {
		t.Fatal(err)
	}

	manifestJSON := `{
		"site": {
			"name": "biassio.com",
			"author": "Lorenzo Biassio",
			"tagline": "Test",
			"bio": ["Hello"],
			"links": [{"label": "GitHub", "url": "/go/github"}]
		},
		"projects": [
			{
				"slug": "basic-demo",
				"title": "Basic Demo",
				"description": "Simple embed demo",
				"tags": ["HTML"],
				"demo": {
					"kind": "static",
					"asset_dir": "basic",
					"entry": "index.html",
					"display": "embed",
					"cross_origin_isolated": false
				}
			},
			{
				"slug": "wasm-threads",
				"title": "WASM Threads",
				"description": "Needs COOP/COEP",
				"tags": ["Rust", "WASM"],
				"demo": {
					"kind": "wasm",
					"asset_dir": "wasm-mt",
					"entry": "index.html",
					"display": "standalone",
					"cross_origin_isolated": true,
					"capabilities": ["wasm", "wasm-threads"],
					"isolated_db": true
				}
			}
		],
		"redirects": [
			{
				"slug": "github",
				"target": "https://github.com/example",
				"status": 302,
				"track": true
			}
		]
	}`
	manifestPath := filepath.Join(tmp, "manifest.json")
	if err := os.WriteFile(manifestPath, []byte(manifestJSON), 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := manifest.Load(manifestPath)
	if err != nil {
		t.Fatalf("manifest.Load failed: %v", err)
	}
	dbMgr, err := database.NewManager(dataDir)
	if err != nil {
		t.Fatalf("database.NewManager failed: %v", err)
	}
	t.Cleanup(func() { _ = dbMgr.Close() })

	srv := &Server{
		Manifest:  store,
		DB:        dbMgr,
		DemosDir:  demosDir,
		StaticDir: staticDir,
	}

	r := chi.NewRouter()
	r.Get("/healthz", srv.HealthCheck)
	r.Get("/go/{slug}", srv.HandleRedirect)
	r.Get("/play/{slug}", srv.ServeDemoAsset)
	r.Get("/play/{slug}/*", srv.ServeDemoAsset)
	r.Route("/api", func(r chi.Router) {
		r.Get("/site", srv.GetSite)
		r.Get("/projects", srv.GetAllProjects)
		r.Get("/projects/{slug}", srv.GetProjectBySlug)
		r.Get("/redirects", srv.GetAllRedirects)
		r.Post("/contact", srv.HandleContact)
	})
	r.NotFound(srv.SPAHandler().ServeHTTP)

	return r, dbMgr
}

func TestEndpointsAndDemoIsolationHeaders(t *testing.T) {
	router, _ := setupTestRouter(t)

	// 1. Healthcheck
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /healthz: expected 200, got %d", rec.Code)
	}

	// 2. Unified projects list
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/projects", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/projects: expected 200, got %d", rec.Code)
	}
	var projects []models.Project
	if err := json.Unmarshal(rec.Body.Bytes(), &projects); err != nil {
		t.Fatalf("unmarshal projects: %v", err)
	}
	if len(projects) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(projects))
	}

	// 3. Project by slug + 404
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/projects/nonexistent", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown project, got %d", rec.Code)
	}

	// 4. Redirect /go/github
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/go/github", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://github.com/example" {
		t.Fatalf("GET /go/github: got %d location=%q", rec.Code, rec.Header().Get("Location"))
	}

	// 5. /play/{slug} trailing-slash redirect
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/play/basic-demo", nil))
	if rec.Code != http.StatusMovedPermanently || rec.Header().Get("Location") != "/play/basic-demo/" {
		t.Fatalf("expected 301 to /play/basic-demo/, got %d %q", rec.Code, rec.Header().Get("Location"))
	}

	// 6. Basic demo has NO COOP/COEP headers
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/play/basic-demo/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /play/basic-demo/: expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Cross-Origin-Opener-Policy") != "" {
		t.Fatalf("expected no COOP header on basic-demo, got %q", rec.Header().Get("Cross-Origin-Opener-Policy"))
	}

	// 7. WASM threads demo gets COOP/COEP/CORP headers and application/wasm MIME type
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/play/wasm-threads/app.wasm", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /play/wasm-threads/app.wasm: expected 200, got %d", rec.Code)
	}
	if got := rec.Header().Get("Cross-Origin-Opener-Policy"); got != "same-origin" {
		t.Fatalf("expected COOP same-origin, got %q", got)
	}
	if got := rec.Header().Get("Cross-Origin-Embedder-Policy"); got != "require-corp" {
		t.Fatalf("expected COEP require-corp, got %q", got)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/wasm") {
		t.Fatalf("expected application/wasm Content-Type, got %q", got)
	}

	// 8. Contact validation + persistence
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(`{"name":"","email":"bad","message":""}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid contact, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/contact", strings.NewReader(`{"name":"Bob","email":"bob@example.com","message":"Nice site!"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid contact, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 9. SPA fallback serves index.html for client routes
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/projects/basic-demo", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "id='spa'") {
		t.Fatalf("expected SPA index.html fallback, got %d %q", rec.Code, rec.Body.String())
	}
}
