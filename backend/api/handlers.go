package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"portfolio/backend/models"
	"strings"

	"github.com/go-chi/chi/v5"
)

type Server struct {
	DB *sql.DB
}

// respondWithError sends a JSON error response.
func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

// respondWithJSON sends a JSON response.
func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to marshal JSON response")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}

func (s *Server) GetAllProjects(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query("SELECT id, title, description, technologies, project_url, image_url FROM projects")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query projects")
		return
	}
	defer rows.Close()

	projects := []models.Project{}
	for rows.Next() {
		var p models.Project
		var technologies string
		if err := rows.Scan(&p.ID, &p.Title, &p.Description, &technologies, &p.ProjectURL, &p.ImageURL); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to scan project")
			return
		}
		p.Technologies = technologies // Keep it as a single string for now
		projects = append(projects, p)
	}

	respondWithJSON(w, http.StatusOK, projects)
}

func (s *Server) GetProjectByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var p models.Project
	var technologies string
	err := s.DB.QueryRow("SELECT id, title, description, technologies, project_url, image_url FROM projects WHERE id = ?", id).Scan(&p.ID, &p.Title, &p.Description, &technologies, &p.ProjectURL, &p.ImageURL)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Project not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to query project")
		}
		return
	}
	p.Technologies = technologies

	respondWithJSON(w, http.StatusOK, p)
}

func (s *Server) GetAllDemos(w http.ResponseWriter, r *http.Request) {
	rows, err := s.DB.Query("SELECT id, title, description, entry_file_path FROM demos")
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query demos")
		return
	}
	defer rows.Close()

	demos := []models.Demo{}
	for rows.Next() {
		var d models.Demo
		if err := rows.Scan(&d.ID, &d.Title, &d.Description, &d.EntryFilePath); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Failed to scan demo")
			return
		}
		demos = append(demos, d)
	}

	respondWithJSON(w, http.StatusOK, demos)
}

func (s *Server) GetDemoByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var d models.Demo
	err := s.DB.QueryRow("SELECT id, title, description, entry_file_path FROM demos WHERE id = ?", id).Scan(&d.ID, &d.Title, &d.Description, &d.EntryFilePath)
	if err != nil {
		if err == sql.ErrNoRows {
			respondWithError(w, http.StatusNotFound, "Demo not found")
		} else {
			respondWithError(w, http.StatusInternalServerError, "Failed to query demo")
		}
		return
	}

	respondWithJSON(w, http.StatusOK, d)
}

type ContactFormPayload struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Message string `json:"message"`
}

func (s *Server) HandleContact(w http.ResponseWriter, r *http.Request) {
	var payload ContactFormPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// For now, just log the submission.
	// In a real application, you'd send an email or save it to the DB.
	log.Printf("Contact form submission: Name=%s, Email=%s, Message=%s", payload.Name, payload.Email, payload.Message)

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Contact form submitted successfully"})
}
