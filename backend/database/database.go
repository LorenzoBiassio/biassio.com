package database

import (
	"database/sql"
	"log"
)

const (
	projectsSchema = `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		technologies TEXT,
		project_url TEXT,
		image_url TEXT
	);`

	demosSchema = `
	CREATE TABLE IF NOT EXISTS demos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT NOT NULL,
		entry_file_path TEXT NOT NULL
	);`
)

// InitializeDatabase creates the necessary database tables if they don't already exist.
func InitializeDatabase(db *sql.DB) {
	log.Println("Initializing database schema...")

	if _, err := db.Exec(projectsSchema); err != nil {
		log.Fatalf("Failed to create projects table: %v", err)
	}

	if _, err := db.Exec(demosSchema); err != nil {
		log.Fatalf("Failed to create demos table: %v", err)
	}

	log.Println("Database schema initialized successfully.")
}

// SeedDatabase populates the database with initial data if it's empty.
func SeedDatabase(db *sql.DB) {
	log.Println("Seeding database...")

	// Seed projects
	var projectCount int
	db.QueryRow("SELECT COUNT(*) FROM projects").Scan(&projectCount)
	if projectCount == 0 {
		_, err := db.Exec(`INSERT INTO projects (title, description, technologies, project_url, image_url) VALUES (?, ?, ?, ?, ?)`,
			"My Personal Website",
			"The very website you are looking at! Built with a Go backend and a SvelteKit frontend, deployed on a hybrid edge architecture.",
			"Go, SvelteKit, SQLite, Docker, Cloudflare",
			"https://github.com/your-username/your-repo-name", // Replace with actual repo URL later
			"/images/placeholder.png",
		)
		if err != nil {
			log.Printf("Failed to seed projects: %v", err)
		} else {
			log.Println("Seeded 1 project.")
		}
	}

	// Seed demos
	var demoCount int
	db.QueryRow("SELECT COUNT(*) FROM demos").Scan(&demoCount)
	if demoCount == 0 {
		_, err := db.Exec(`INSERT INTO demos (title, description, entry_file_path) VALUES (?, ?, ?)`,
			"Hello World App",
			"A simple 'Hello World' application to demonstrate the iframe-based demo playground.",
			"/demos/hello-world/index.html",
		)
		if err != nil {
			log.Printf("Failed to seed demos: %v", err)
		} else {
			log.Println("Seeded 1 demo.")
		}
	}
}
