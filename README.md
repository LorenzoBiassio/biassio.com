# biassio.com

Personal website, unified projects & interactive tech demos host (WASM, WebGPU, and Go-backed), and short-link redirector—built with Go + SvelteKit for an OCI VM.

## Architecture

- **`/content/manifest.json`**: Git-tracked single source of truth for site metadata, unified projects/demos, and `/go/{slug}` redirects (validated at startup against the schema in `content/manifest.schema.json`).
- **`/demos/<asset_dir>/`**: Static/WASM/WebGPU demo bundles served by Go at `/play/{slug}/*`, with per-demo `COOP`/`COEP` headers when `cross_origin_isolated: true`.
- **`/backend`**: Go HTTP server (`chi` + pure-Go `modernc.org/sqlite`) that:
  - Serves `/api/*` from the manifest and `data/site.db`
  - Serves `/go/{slug}` redirects (with optional hit tracking in `data/site.db`)
  - Serves `/play/{slug}/*` demo bundles (with `.wasm` MIME type and optional COOP/COEP)
  - Manages isolated per-demo SQLite databases at `data/demos/{slug}.db` (`WAL` mode)
  - Serves the built SvelteKit SPA (`frontend/build`) on the same origin in production
- **`/frontend`**: SvelteKit 2 / Svelte 5 SPA built with `@sveltejs/adapter-static` (`fallback: 'index.html'`). In dev, Vite proxies `/api`, `/play`, and `/go` to `http://localhost:8080`.

## Prerequisites

- Go 1.24+
- Node.js 20+

## Local Development

```bash
# Terminal 1 — Backend
cd backend
go mod tidy
go run main.go

# Terminal 2 — Frontend
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. All API, redirect, and demo requests proxy to Go on `:8080`.

## Environment Variables (Backend)

| Variable | Default | Purpose |
| :--- | :--- | :--- |
| `PORT` | `8080` | HTTP listen port |
| `MANIFEST_PATH` | `../content/manifest.json` | Path to manifest file |
| `DEMOS_DIR` | `../demos` | Root directory for demo bundles |
| `DATA_DIR` | `./data` | SQLite storage (`site.db` and `demos/<slug>.db`) |
| `STATIC_DIR` | `../frontend/build` | Built SvelteKit SPA directory |
| `ALLOWED_ORIGINS` | `http://localhost:5173,http://127.0.0.1:5173` | Allowed CORS origins |
