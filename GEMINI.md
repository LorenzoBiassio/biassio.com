
# Gemini Agent Instructions

This document provides instructions for the Gemini agent on how to interact with the `biassio.com` project.

## 1. Project Overview

-   **Frameworks**: Go (backend), SvelteKit (frontend)
-   **Database**: SQLite
-   **Package Managers**: Go Modules (`go mod`), npm

## 2. File Paths

-   **Backend Root**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend`
-   **Frontend Root**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/frontend`
-   **Backend Main File**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend/main.go`
-   **Frontend Main Layout**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/frontend/src/routes/+layout.svelte`
-   **Frontend Home Page**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/frontend/src/routes/+page.svelte`
-   **API Handlers**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend/api/handlers.go`
-   **Database Initialization**: `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend/database/database.go`

## 3. Common Commands

### 3.1. Backend

-   **Run development server**:
    ```bash
    cd C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend && go run main.go
    ```
-   **Tidy dependencies**:
    ```bash
    cd C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend && go mod tidy
    ```

### 3.2. Frontend

-   **Run development server**:
    ```bash
    cd C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/frontend && npm run dev
    ```
-   **Install dependencies**:
    ```bash
    cd C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/frontend && npm install
    ```
-   **Build for production**:
    ```bash
    cd C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/frontend && npm run build
    ```

## 4. Testing and Validation

### 4.1. Backend

-   The backend has no automated tests yet. To validate changes, manually test the API endpoints using a tool like `curl` or by running the frontend and observing its behavior.

### 4.2. Frontend

-   The frontend has no automated tests yet. To validate changes, run the development server and manually test the UI in a browser.

## 5. Agent Workflow Example

**Request**: Add a new project to the portfolio.

1.  **Analyze**: Understand that a new project needs to be added to the database.
2.  **Plan**:
    -   Modify the `database/database.go` file to add the new project to the `SeedDatabase` function.
3.  **Implement**:
    -   Use the `replace` tool to add the new project data to the `SeedDatabase` function in `C:/Users/lorenzo/Documents/_Pessoal/Software/biassio.com/backend/database/database.go`.
4.  **Verify**:
    -   Run the backend server.
    -   Use `curl` or a browser to check the `http://localhost:8080/api/projects` endpoint to confirm the new project is present.
