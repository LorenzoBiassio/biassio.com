package models

// Project represents a single portfolio project.
type Project struct {
	ID           int64    `json:"id"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Technologies string   `json:"technologies"` // Stored as comma-separated string in DB
	ProjectURL   string   `json:"project_url"`
	ImageURL     string   `json:"image_url"`
}

// Demo represents a single interactive demo.
type Demo struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	EntryFilePath string `json:"entry_file_path"`
}
