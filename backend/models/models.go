package models

const (
	DemoKindStatic    = "static"
	DemoKindWASM      = "wasm"
	DemoKindWebGPU    = "webgpu"
	DemoKindFullstack = "fullstack"
	DemoKindExternal  = "external"

	DemoDisplayEmbed      = "embed"
	DemoDisplayStandalone = "standalone"
)

// Manifest is the root configuration loaded from content/manifest.json.
type Manifest struct {
	Site      SiteInfo   `json:"site"`
	Projects  []Project  `json:"projects"`
	Redirects []Redirect `json:"redirects"`
}

// SiteInfo describes the portfolio owner and top-level metadata.
type SiteInfo struct {
	Name    string       `json:"name"`
	Author  string       `json:"author"`
	Tagline string       `json:"tagline"`
	Bio     []string     `json:"bio"`
	Links   []SocialLink `json:"links"`
}

// SocialLink represents an external or redirect link shown on the site.
type SocialLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// Project represents a portfolio project or interactive demo entry in the manifest.
type Project struct {
	Slug        string       `json:"slug"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Tags        []string     `json:"tags"`
	RepoURL     string       `json:"repo_url,omitempty"`
	LiveURL     string       `json:"live_url,omitempty"`
	Featured    bool         `json:"featured,omitempty"`
	Demo        *DemoRuntime `json:"demo,omitempty"`
}

// DemoRuntime declares how a project's interactive demo is served, isolated, and rendered.
type DemoRuntime struct {
	Kind                string   `json:"kind"`
	AssetDir            string   `json:"asset_dir,omitempty"`
	Entry               string   `json:"entry"`
	Display             string   `json:"display"`
	CrossOriginIsolated bool     `json:"cross_origin_isolated"`
	Capabilities        []string `json:"capabilities"`
	BackendAPI          bool     `json:"backend_api"`
	IsolatedDB          bool     `json:"isolated_db"`
	PlayURL             string   `json:"play_url"`
}

// Redirect defines a short URL served at /go/{slug}.
type Redirect struct {
	Slug        string `json:"slug"`
	Target      string `json:"target"`
	Status      int    `json:"status"`
	Description string `json:"description,omitempty"`
	Track       bool   `json:"track"`
}

// ContactFormPayload is the request payload for POST /api/contact.
type ContactFormPayload struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}
