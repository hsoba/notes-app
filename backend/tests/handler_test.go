package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"notes-app/data"
	"notes-app/note"
	"notes-app/shared/models"
)

// setupRouter initializes the Gin router and handlers for testing.
func setupRouter() *gin.Engine {
	// Set Gin to TestMode to suppress unnecessary debug output
	gin.SetMode(gin.TestMode) 
	router := gin.Default()
	
	// Initialize in-memory store and handler
	store := data.NewStore()
	handler := note.NewHandler(store)
	
	// Register routes
	router.POST("/notes", handler.CreateNote)
	router.GET("/notes", handler.ListNotes)
	router.DELETE("/notes/:id", handler.DeleteNote)
	return router
}

// Helper to execute a request
func executeRequest(router *gin.Engine, method, url string, body interface{}) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		req, _ = http.NewRequest(method, url, bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, _ = http.NewRequest(method, url, nil)
	}
	
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// --- 1. Happy Path: Create Note ---
func TestCreateNote_Success(t *testing.T) {
	router := setupRouter()
	
	payload := models.CreateNoteRequest{
		Title:   "First Note", 
		Content: "This is some test content.",
	}

	w := executeRequest(router, "POST", "/notes", payload)

	assert.Equal(t, http.StatusCreated, w.Code)
	
	var responseNote models.Note
	err := json.Unmarshal(w.Body.Bytes(), &responseNote)
	
	assert.Nil(t, err)
	assert.Equal(t, "First Note", responseNote.Title)
	assert.Equal(t, payload.Content, responseNote.Content)
	assert.NotEmpty(t, responseNote.ID)
}

// --- 2. Happy Path: Create Note with Padding (Should Trim) ---
func TestCreateNote_Trimming(t *testing.T) {
	router := setupRouter()
	
	payload := models.CreateNoteRequest{
		Title:   "  Padded Title  ", // Should be trimmed
		Content: "\tPadded Content\n", // Should be trimmed
	}

	w := executeRequest(router, "POST", "/notes", payload)

	assert.Equal(t, http.StatusCreated, w.Code)
	
	var responseNote models.Note
	json.Unmarshal(w.Body.Bytes(), &responseNote)
	
	// Check that the returned note has been trimmed
	assert.Equal(t, "Padded Title", responseNote.Title)
	assert.Equal(t, "Padded Content", responseNote.Content)
}


// --- 3. Error Path: Missing Required Field (Gin Binding Failure) ---
func TestCreateNote_MissingField(t *testing.T) {
	router := setupRouter()
	
	// Missing "content" field
	payload := map[string]string{"title": "Missing content"} 
	w := executeRequest(router, "POST", "/notes", payload)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Title and Content are required.")
}

// --- 4. Error Path: Whitespace Only Input (Custom Validation Failure) ---
func TestCreateNote_WhitespaceOnly(t *testing.T) {
	router := setupRouter()
	
	// Content is only spaces
	payload := models.CreateNoteRequest{
		Title:   "Valid Title", 
		Content: "    \t \n",
	} 
	w := executeRequest(router, "POST", "/notes", payload)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Title and Content must contain at least one visible character.")
}

// --- 5. Happy Path: List Notes ---
func TestListNotes_Success(t *testing.T) {
	router := setupRouter()
	
	// Setup: Create two notes
	note1 := models.CreateNoteRequest{Title: "Note A", Content: "Content A"}
	note2 := models.CreateNoteRequest{Title: "Note B", Content: "Content B"}
	executeRequest(router, "POST", "/notes", note1)
	executeRequest(router, "POST", "/notes", note2)

	w := executeRequest(router, "GET", "/notes", nil)

	assert.Equal(t, http.StatusOK, w.Code)
	
	var notes []models.Note
	err := json.Unmarshal(w.Body.Bytes(), &notes)
	
	assert.Nil(t, err)
	assert.Len(t, notes, 2)
	assert.Equal(t, "Note A", notes[0].Title)
}

// --- 6. Happy Path: Delete Note ---
func TestDeleteNote_Success(t *testing.T) {
	router := setupRouter()
	
	// Setup: Create a note to delete
	payload := models.CreateNoteRequest{Title: "To Delete", Content: "Delete me"}
	wCreate := executeRequest(router, "POST", "/notes", payload)
	
	var createdNote models.Note
	json.Unmarshal(wCreate.Body.Bytes(), &createdNote)

	// Test: Delete the created note
	wDelete := executeRequest(router, "DELETE", "/notes/"+createdNote.ID, nil)

	assert.Equal(t, http.StatusNoContent, wDelete.Code) // 204 No Content

	// Verification: Try to fetch all notes (should be one fewer)
	wList := executeRequest(router, "GET", "/notes", nil)
	var notes []models.Note
	json.Unmarshal(wList.Body.Bytes(), &notes)
	assert.Len(t, notes, 0)
}

// --- 7. Error Path: Delete Note (Not Found) ---
func TestDeleteNote_NotFound(t *testing.T) {
	router := setupRouter()
	
	nonExistentID := "nonexistent123"
	w := executeRequest(router, "DELETE", "/notes/"+nonExistentID, nil)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Body.String(), "Note not found")
}