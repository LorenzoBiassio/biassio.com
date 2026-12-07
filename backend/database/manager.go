package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

const siteSchema = `
CREATE TABLE IF NOT EXISTS redirect_hits (
	slug TEXT PRIMARY KEY,
	hits INTEGER NOT NULL DEFAULT 0,
	last_hit_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS contact_messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	email TEXT NOT NULL,
	message TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

// Manager owns the site's runtime SQLite database and lazily opens isolated
// per-demo SQLite databases under <dataDir>/demos/<slug>.db.
type Manager struct {
	dataDir string
	siteDB  *sql.DB

	mu      sync.RWMutex
	demoDBs map[string]*sql.DB
}

// NewManager initializes the data directories and the primary site.db database.
func NewManager(dataDir string) (*Manager, error) {
	demosDataDir := filepath.Join(dataDir, "demos")
	if err := os.MkdirAll(demosDataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data directories: %w", err)
	}

	siteDB, err := openSQLite(filepath.Join(dataDir, "site.db"))
	if err != nil {
		return nil, fmt.Errorf("open site.db: %w", err)
	}

	if _, err := siteDB.Exec(siteSchema); err != nil {
		_ = siteDB.Close()
		return nil, fmt.Errorf("init site.db schema: %w", err)
	}

	return &Manager{
		dataDir: dataDir,
		siteDB:  siteDB,
		demoDBs: make(map[string]*sql.DB),
	}, nil
}

// DemoDB opens (or returns a cached) isolated SQLite database for a demo slug.
// Callers should verify the demo has runtime.isolated_db == true in the manifest.
func (m *Manager) DemoDB(slug string) (*sql.DB, error) {
	m.mu.RLock()
	if db, ok := m.demoDBs[slug]; ok {
		m.mu.RUnlock()
		return db, nil
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()

	if db, ok := m.demoDBs[slug]; ok {
		return db, nil
	}

	dbPath := filepath.Join(m.dataDir, "demos", slug+".db")
	db, err := openSQLite(dbPath)
	if err != nil {
		return nil, fmt.Errorf("open isolated demo db %q: %w", slug, err)
	}

	m.demoDBs[slug] = db
	return db, nil
}

// RecordRedirectHit increments the click counter for a tracked redirect slug.
func (m *Manager) RecordRedirectHit(ctx context.Context, slug string) error {
	_, err := m.siteDB.ExecContext(ctx, `
		INSERT INTO redirect_hits (slug, hits, last_hit_at)
		VALUES (?, 1, CURRENT_TIMESTAMP)
		ON CONFLICT(slug) DO UPDATE SET
			hits = hits + 1,
			last_hit_at = CURRENT_TIMESTAMP
	`, slug)
	return err
}

// SaveContactMessage stores a validated contact submission in site.db.
func (m *Manager) SaveContactMessage(ctx context.Context, name, email, message string) error {
	_, err := m.siteDB.ExecContext(ctx, `
		INSERT INTO contact_messages (name, email, message)
		VALUES (?, ?, ?)
	`, name, email, message)
	return err
}

// Close cleanly closes the site database and all open demo databases.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errs []error
	for slug, db := range m.demoDBs {
		if err := db.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close demo db %q: %w", slug, err))
		}
		delete(m.demoDBs, slug)
	}
	if m.siteDB != nil {
		if err := m.siteDB.Close(); err != nil {
			errs = append(errs, fmt.Errorf("close site.db: %w", err))
		}
	}
	return errors.Join(errs...)
}

func openSQLite(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Single open connection avoids SQLITE_BUSY write contention in WAL mode.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	}
	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("apply %q: %w", pragma, err)
		}
	}

	return db, nil
}
