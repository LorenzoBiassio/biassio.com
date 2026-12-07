package manifest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"portfolio/backend/models"
	"regexp"
	"strings"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Store provides validated, read-only access to the loaded site manifest.
type Store struct {
	data            models.Manifest
	projectsBySlug  map[string]models.Project
	redirectsBySlug map[string]models.Redirect
}

// Load reads, parses, normalizes, and validates a manifest.json file.
func Load(manifestPath string) (*Store, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read manifest %q: %w", manifestPath, err)
	}

	var m models.Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("parse manifest %q: %w", manifestPath, err)
	}

	if err := validateAndNormalize(&m); err != nil {
		return nil, fmt.Errorf("invalid manifest %q: %w", manifestPath, err)
	}

	store := &Store{
		data:            m,
		projectsBySlug:  make(map[string]models.Project, len(m.Projects)),
		redirectsBySlug: make(map[string]models.Redirect, len(m.Redirects)),
	}

	for _, p := range m.Projects {
		store.projectsBySlug[p.Slug] = p
	}
	for _, r := range m.Redirects {
		store.redirectsBySlug[r.Slug] = r
	}

	return store, nil
}

func validateAndNormalize(m *models.Manifest) error {
	if strings.TrimSpace(m.Site.Name) == "" {
		return fmt.Errorf("site.name is required")
	}
	if strings.TrimSpace(m.Site.Author) == "" {
		return fmt.Errorf("site.author is required")
	}
	if m.Site.Bio == nil {
		m.Site.Bio = []string{}
	}
	if m.Site.Links == nil {
		m.Site.Links = []models.SocialLink{}
	}

	if m.Projects == nil {
		m.Projects = []models.Project{}
	}
	seenProjects := make(map[string]struct{}, len(m.Projects))
	for i := range m.Projects {
		p := &m.Projects[i]
		if !slugPattern.MatchString(p.Slug) {
			return fmt.Errorf("projects[%d]: invalid slug %q", i, p.Slug)
		}
		if _, exists := seenProjects[p.Slug]; exists {
			return fmt.Errorf("duplicate project slug %q", p.Slug)
		}
		seenProjects[p.Slug] = struct{}{}
		if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Description) == "" {
			return fmt.Errorf("project %q: title and description are required", p.Slug)
		}
		if p.Tags == nil {
			p.Tags = []string{}
		}

		if p.Demo != nil {
			if err := validateAndNormalizeDemo(p.Slug, p.Demo); err != nil {
				return err
			}
		}
	}

	if m.Redirects == nil {
		m.Redirects = []models.Redirect{}
	}
	seenRedirects := make(map[string]struct{}, len(m.Redirects))
	for i := range m.Redirects {
		r := &m.Redirects[i]
		if !slugPattern.MatchString(r.Slug) {
			return fmt.Errorf("redirects[%d]: invalid slug %q", i, r.Slug)
		}
		if _, exists := seenRedirects[r.Slug]; exists {
			return fmt.Errorf("duplicate redirect slug %q", r.Slug)
		}
		seenRedirects[r.Slug] = struct{}{}
		if !isValidRedirectTarget(r.Target) {
			return fmt.Errorf("redirect %q: target must start with http://, https://, or /", r.Slug)
		}
		if r.Status == 0 {
			r.Status = http.StatusFound
		}
		switch r.Status {
		case http.StatusMovedPermanently, http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		default:
			return fmt.Errorf("redirect %q: unsupported status %d", r.Slug, r.Status)
		}
	}

	return nil
}

func validateAndNormalizeDemo(slug string, d *models.DemoRuntime) error {
	if !isValidDemoKind(d.Kind) {
		return fmt.Errorf("project %q demo: unsupported kind %q", slug, d.Kind)
	}
	if d.Display != models.DemoDisplayEmbed && d.Display != models.DemoDisplayStandalone {
		return fmt.Errorf("project %q demo: unsupported display %q", slug, d.Display)
	}
	if d.Capabilities == nil {
		d.Capabilities = []string{}
	}

	if d.Kind == models.DemoKindExternal {
		if !strings.HasPrefix(d.Entry, "http://") && !strings.HasPrefix(d.Entry, "https://") {
			return fmt.Errorf("project %q external demo: entry must be an http(s) URL", slug)
		}
		d.PlayURL = d.Entry
		return nil
	}

	if !isSafeRelativePath(d.AssetDir) {
		return fmt.Errorf("project %q demo: asset_dir %q must be a safe relative path", slug, d.AssetDir)
	}
	if !isSafeRelativePath(d.Entry) {
		return fmt.Errorf("project %q demo: entry %q must be a safe relative path", slug, d.Entry)
	}
	cleanEntry := strings.TrimPrefix(path.Clean("/"+d.Entry), "/")
	if cleanEntry == "" || cleanEntry == "index.html" {
		d.PlayURL = "/play/" + slug + "/"
	} else {
		d.PlayURL = "/play/" + slug + "/" + cleanEntry
	}
	return nil
}

func isValidDemoKind(kind string) bool {
	switch kind {
	case models.DemoKindStatic, models.DemoKindWASM, models.DemoKindWebGPU, models.DemoKindFullstack, models.DemoKindExternal:
		return true
	default:
		return false
	}
}

func isSafeRelativePath(p string) bool {
	p = strings.TrimSpace(p)
	if p == "" || filepath.IsAbs(p) || strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return false
	}
	cleaned := filepath.Clean(p)
	return cleaned != "." && cleaned != ".." && !strings.HasPrefix(cleaned, ".."+string(filepath.Separator))
}

func isValidRedirectTarget(target string) bool {
	return strings.HasPrefix(target, "https://") ||
		strings.HasPrefix(target, "http://") ||
		(strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "//"))
}

func (s *Store) Site() models.SiteInfo {
	return s.data.Site
}

func (s *Store) Projects() []models.Project {
	return s.data.Projects
}

func (s *Store) ProjectBySlug(slug string) (models.Project, bool) {
	p, ok := s.projectsBySlug[slug]
	return p, ok
}

func (s *Store) Redirects() []models.Redirect {
	return s.data.Redirects
}

func (s *Store) RedirectBySlug(slug string) (models.Redirect, bool) {
	r, ok := s.redirectsBySlug[slug]
	return r, ok
}
