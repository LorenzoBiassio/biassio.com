package database

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestManagerSiteAndIsolatedDemoDBs(t *testing.T) {
	dataDir := t.TempDir()
	mgr, err := NewManager(dataDir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	defer func() {
		if err := mgr.Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
	}()

	ctx := context.Background()

	// Track redirect hits twice and verify increment.
	if err := mgr.RecordRedirectHit(ctx, "github"); err != nil {
		t.Fatalf("RecordRedirectHit 1 failed: %v", err)
	}
	if err := mgr.RecordRedirectHit(ctx, "github"); err != nil {
		t.Fatalf("RecordRedirectHit 2 failed: %v", err)
	}

	var hits int
	if err := mgr.siteDB.QueryRowContext(ctx, "SELECT hits FROM redirect_hits WHERE slug = ?", "github").Scan(&hits); err != nil {
		t.Fatalf("query redirect_hits failed: %v", err)
	}
	if hits != 2 {
		t.Fatalf("expected 2 redirect hits, got %d", hits)
	}

	// Save contact message.
	if err := mgr.SaveContactMessage(ctx, "Alice", "alice@example.com", "Hello!"); err != nil {
		t.Fatalf("SaveContactMessage failed: %v", err)
	}
	var msgCount int
	if err := mgr.siteDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM contact_messages").Scan(&msgCount); err != nil {
		t.Fatalf("query contact_messages failed: %v", err)
	}
	if msgCount != 1 {
		t.Fatalf("expected 1 contact message, got %d", msgCount)
	}

	// Open an isolated demo DB and verify separate file + caching.
	demoDB1, err := mgr.DemoDB("gpu-fluid")
	if err != nil {
		t.Fatalf("DemoDB failed: %v", err)
	}
	demoDB2, err := mgr.DemoDB("gpu-fluid")
	if err != nil {
		t.Fatalf("second DemoDB call failed: %v", err)
	}
	if demoDB1 != demoDB2 {
		t.Fatal("expected DemoDB to return cached *sql.DB instance")
	}

	if _, err := demoDB1.ExecContext(ctx, "CREATE TABLE presets (id INTEGER PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatalf("create table in demo DB failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "demos", "gpu-fluid.db")); err != nil {
		t.Fatalf("expected isolated demo db file to exist: %v", err)
	}
}
