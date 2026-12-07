# Project Context: biassio.com

## 1. Core Architecture

Single-origin personal site and demo host designed to run behind Caddy on an OCI VM:

- **Manifest (`/content/manifest.json`)**: Git-tracked configuration for `site`, `projects` (each optionally carrying a `demo` runtime block), and `redirects`.
- **Demo Bundles (`/demos/<asset_dir>/`)**: Client-side static, WASM, and WebGPU demo assets served by Go at `/play/{slug}/*`.
- **Backend (`/backend`)**: Go (`chi` + pure-Go `modernc.org/sqlite`) serving:
  - `GET /healthz`
  - `GET /api/site`
  - `GET /api/projects`, `GET /api/projects/{slug}`
  - `GET /api/redirects`
  - `POST /api/contact` (validated, persisted to `<DATA_DIR>/site.db`)
  - `GET /go/{slug}` (manifest redirects, optionally tracked in `<DATA_DIR>/site.db`)
  - `GET /play/{slug}` & `GET /play/{slug}/*` (serves demo bundles; applies `COOP`/`COEP`/`CORP` headers when `demo.cross_origin_isolated` is `true`)
  - SPA fallback serving `<STATIC_DIR>/index.html` for SvelteKit routes
  - `database.Manager.DemoDB(slug)` for lazily opening isolated per-demo SQLite databases (`<DATA_DIR>/demos/<slug>.db`, WAL mode)
- **Frontend (`/frontend`)**: SvelteKit 2 + Svelte 5 static SPA (`@sveltejs/adapter-static` with `fallback: 'index.html'`). Routes: `/` (About), `/projects` (unified Projects & Demos with filters), `/projects/[slug]` (embedded or standalone demo launcher with WebGPU/WASM capability checks), `/contact`.
