# 📝 Simple In-Memory Notes Application (Go + Gin)

This is a minimalist RESTful API service for managing notes, built using Go and the Gin web framework. This version uses a simple **in-memory map** as the data store, meaning all notes will be lost when the server is stopped or restarted.

## ✨ Features

* **CRUD Operations:** Create, List, and Delete notes.
* **In-Memory Store:** Fast, temporary data storage using Go maps.
* **Input Validation:** Ensures that note titles and content are not empty or composed only of whitespace.
* **Structured Logging:** Custom middleware for logging request details and attached errors.

## 🚀 Getting Started

### Prerequisites

You need Go installed on your system (version 1.18 or higher recommended).

### Installation and Running

1.  **Clone the repo:**
    Clone the repo and open the folder in VS Code
    
    Then, change directory in VS Code terminal to backend

2.  **Initialize and Tidy Modules:**
    This command resolves dependencies (like Gin) and links your internal packages.
    ```bash
    go mod tidy
    ```

3.  **Run the Backend Application:**
    The server will start on port `8080`.
    ```bash
    go run main.go
    ```

You should see output similar to this, indicating the server is running:

```bash
2025/11/16 19:15:00 Server listening on :8080. Press Ctrl+C to stop.
```

4.  **Run the Frontend:**

    Open index.html in any browser (preferably Chrome) and start creating, fetching, and deleting notes.

## 💻 API Endpoints

The application exposes the following RESTful endpoints on `http://localhost:8080`:

| Method | Path | Description | Request Body (JSON) | Response Body |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/health` | Check the server status. | None | `{"status": "ok"}` |
| `GET` | `/notes` | Retrieve a list of all notes stored in memory. | None | `[ { "id": "...", "title": "...", "content": "..." }, ... ]` |
| `POST` | `/notes` | Create a new note. | `{ "title": "string", "content": "string" }` | Created `Note` object, including the generated `id`. |
| `DELETE` | `/notes/:id` | Delete a note by its unique ID. | None | Status `204 No Content` on success. |

## 🧪 Running Tests

The test suite ensures the API handlers, custom validation, and error handling work as expected.

Run all tests from the project root directory:

```bash
go test -v ./...
```

You should see output similar to this, indicating all tests have passed
```bash
ok      notes-app/tests 0.488s
```

## 🛑 Important Note on Data

Again, since this application uses an in-memory data store (map[string]Note), any data created will be lost when the server process is stopped (e.g., pressing Ctrl+C or rebooting the machine).