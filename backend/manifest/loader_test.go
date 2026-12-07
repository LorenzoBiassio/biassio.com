package manifest

import (
	"path/filepath"
	"testing"
)

func TestLoadRepoManifest(t *testing.T) {
	manifestPath := filepath.Join("..", "..", "content", "manifest.json")
	store, err := Load(manifestPath)
	if err != nil {
		t.Fatalf("Load(%q) failed: %v", manifestPath, err)
	}

	if store.Site().Name == "" || store.Site().Author == "" {
		t.Fatalf("expected non-empty site name and author, got %+v", store.Site())
	}

	if len(store.Projects()) < 2 {
		t.Fatalf("expected seeded manifest projects, got %d", len(store.Projects()))
	}

	hw, ok := store.ProjectBySlug("hello-world")
	if !ok {
		t.Fatal("expected hello-world project to exist")
	}
	if hw.Demo == nil {
		t.Fatal("expected hello-world project to have a demo runtime")
	}
	if hw.Demo.PlayURL != "/play/hello-world/" {
		t.Fatalf("expected PlayURL /play/hello-world/, got %q", hw.Demo.PlayURL)
	}

	gh, ok := store.RedirectBySlug("github")
	if !ok {
		t.Fatal("expected github redirect to exist")
	}
	if gh.Status != 302 {
		t.Fatalf("expected status 302, got %d", gh.Status)
	}
}
