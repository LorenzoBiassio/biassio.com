# Personal Portfolio Website

This repository contains the source code for a personal portfolio website, built with a modern, decoupled architecture. It features a Go backend API that serves data from an SQLite database, and a SvelteKit frontend that consumes the API.

## Core Architecture

The project is split into two distinct and decoupled sub-projects:

-   **`/backend`**: A self-contained Go application that provides and manages data via a RESTful API. It is stateful, as it directly manages the `portfolio.db` SQLite database file.
-   **`/frontend`**: A pure Single Page Application (SPA) built with SvelteKit. Its only job is to present the UI and consume data from the backend API. It is entirely stateless and built to be deployed as a static site.

This separation ensures that development on either part can happen independently and that each component is optimized for its specific role.

## Prerequisites

To run this project locally, you will need:

-   [Go](https://go.dev/doc/install) (version 1.21 or later recommended)
-   [Node.js](https://nodejs.org/en/download/) (version 18 or later recommended)

## Development Setup

You will need to run two separate terminal sessions for the backend and frontend.

### Backend Setup

1.  **Navigate to the backend directory:**
    ```bash
    cd backend
    ```

2.  **Tidy dependencies:**
    This will download the necessary Go modules (like Chi router).
    ```bash
    go mod tidy
    ```

3.  **Run the server:**
    ```bash
    go run main.go
    ```

    The backend server will start on `http://localhost:8080`. The first time you run it, it will create a `portfolio.db` file and seed it with sample data for one project and one demo.

### Frontend Setup

1.  **Navigate to the frontend directory:**
    ```bash
    cd frontend
    ```

2.  **Install dependencies:**
    ```bash
    npm install
    ```

3.  **Run the development server:**
    ```bash
    npm run dev
    ```

    The SvelteKit development server will start, typically on `http://localhost:5173`. You can now open this URL in your browser to see the website. The frontend will make requests to the backend API running on port 8080 to fetch data for the "Projects" and "Demos" pages.
