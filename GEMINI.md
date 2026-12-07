# Gemini Agent Instructions

This document provides instructions for working with the `biassio.com` project.

## 1. Project Overview

- **Manifest**: `content/manifest.json` (schema: `content/manifest.schema.json`)
- **Demo Bundles**: `demos/<asset_dir>/`
- **Backend**: Go (`chi`, pure-Go `modernc.org/sqlite`), serving `/api/*`, `/go/{slug}`, `/play/{slug}/*`, and the built SvelteKit SPA
- **Frontend**: SvelteKit 2 + Svelte 5 (`@sveltejs/adapter-static` SPA fallback)

## 2. Key File Paths

- **Manifest**: `content/manifest.json`
- **Backend Entrypoint**: `backend/main.go`
- **Manifest Loader**: `backend/manifest/loader.go`
- **SQLite Manager**: `backend/database/manager.go`
- **API Handlers**: `backend/api/handlers.go`
- **Frontend Layout**: `frontend/src/routes/+layout.svelte`
- **Unified Projects & Demos**: `frontend/src/routes/projects/+page.svelte` and `frontend/src/routes/projects/[slug]/+page.svelte`

## 3. Common Commands

### Backend
```bash
cd backend && go mod tidy && go test ./... && go run main.go
```

### Frontend
```bash
cd frontend && npm install && npm run dev
cd frontend && npm run build
```

## 4. Adding a Project, Demo, or Redirect

1. Edit `content/manifest.json`.
2. If adding a self-hosted demo (`static`, `wasm`, `webgpu`, `fullstack`), place its build output in `demos/<asset_dir>/` and set `demo.cross_origin_isolated: true` + `demo.display: "standalone"` when `SharedArrayBuffer` / WASM threads or full-viewport WebGPU is needed.
3. If the demo needs isolated persistence, set `demo.isolated_db: true` and open its database via `server.DB.DemoDB(slug)`.
