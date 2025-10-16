
# Project Context: Personal Portfolio Website

This document provides a detailed technical overview of the personal portfolio website project.

## 1. Core Architecture

The project is a monolith composed of two main, decoupled parts: a Go backend and a SvelteKit frontend.

-   **Backend**: A stateful Go application responsible for serving data via a RESTful API. It uses an SQLite database (`portfolio.db`) to store project and demo information.
-   **Frontend**: A stateless Single Page Application (SPA) built with SvelteKit. It consumes the backend API and is designed for static deployment.

This decoupled architecture allows for independent development and deployment of the backend and frontend.

## 2. Backend Details

The backend is a standard Go application using the `net/http` package for the web server and the `go-chi/chi` library for routing.

### 2.1. Project Structure

```
backend/
├── api/
│   ├── handlers.go      # API route handlers
│   └── middleware.go    # CORS middleware
├── database/
│   ├── database.go      # Database initialization and seeding
│   └── portfolio.db     # SQLite database file (created at runtime)
├── models/
│   └── models.go        # Data models (Project, Demo)
├── go.mod               # Go module dependencies
└── main.go              # Main application entry point
```

### 2.2. API Endpoints

All endpoints are prefixed with `/api`.

-   `GET /projects`: Returns a list of all projects.
-   `GET /projects/{id}`: Returns a single project by its ID.
-   `GET /demos`: Returns a list of all demos.
-   `GET /demos/{id}`: Returns a single demo by its ID.
-   `POST /contact`: Handles contact form submissions (currently logs the data).

### 2.3. Database

The backend uses an SQLite database file (`portfolio.db`) located in the `backend` directory. The database schema is defined and initialized in `database/database.go`. The database is also seeded with initial data for development purposes.

### 2.4. Running the Backend

1.  Navigate to the `backend` directory.
2.  Run `go mod tidy` to install dependencies.
3.  Run `go run main.go` to start the server on `http://localhost:8080`.

## 3. Frontend Details

The frontend is a SvelteKit application configured to be a static site.

### 3.1. Project Structure

```
frontend/
├── src/
│   ├── lib/               # Svelte components and utilities
│   ├── routes/            # SvelteKit routes
│   │   ├── +layout.svelte # Main layout component
│   │   └── +page.svelte   # Home page
│   ├── styles/
│   │   └── main.css       # Global CSS styles
│   └── app.html           # Main HTML template
├── static/                # Static assets
├── svelte.config.js       # SvelteKit configuration
└── vite.config.js         # Vite configuration
```

### 3.2. Key Dependencies

-   **SvelteKit**: The core framework.
-   **`@sveltejs/adapter-static`**: For building a static site.
-   **Vite**: The build tool.

### 3.3. Running the Frontend

1.  Navigate to the `frontend` directory.
2.  Run `npm install` to install dependencies.
3.  Run `npm run dev` to start the development server, typically on `http://localhost:5173`.

## 4. Development Workflow

For local development, both the backend and frontend servers must be running simultaneously in separate terminals. The frontend makes API calls to the backend to fetch data.
