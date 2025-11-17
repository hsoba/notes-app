package note

import (
    "net/http"
	"strings"
	"errors"

    "github.com/gin-gonic/gin"
    "notes-app/data"
	"notes-app/shared/models"
)

// Handler provides the API endpoints, taking the data store as a dependency.
type Handler struct {
    Store *data.Store
}

// Define a specific error for logging clarity
var ErrValidationFailed = errors.New("input validation failed: title or content is empty after trimming whitespace")

// NewHandler creates a new handler instance.
func NewHandler(s *data.Store) *Handler {
    return &Handler{Store: s}
}

// ListNotes godoc
// @Summary List all notes
// @Produce json
// @Success 200 {array} note.Note
// @Router /notes [get]
func (h *Handler) ListNotes(c *gin.Context) {
    notes := h.Store.GetAllNotes()
    c.JSON(http.StatusOK, notes)
}

// CreateNote godoc
// @Summary Create a new note
// @Accept json
// @Produce json
// @Param note body note.CreateNoteRequest true "Note data"
// @Success 201 {object} note.Note
// @Failure 400 {object} gin.H "Invalid input"
// @Router /notes [post]
func (h *Handler) CreateNote(c *gin.Context) {
    var req models.CreateNoteRequest
    
    // 1. Gin Binding (checks if fields are present)
    if err := c.ShouldBindJSON(&req); err != nil {
        c.Error(err) // Log the binding error
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload. Title and Content are required."})
        return
    }

    // 2. Custom Validation (checks for meaningful content)
    title := strings.TrimSpace(req.Title)
    content := strings.TrimSpace(req.Content)
    
    if title == "" || content == "" {
        // Attach the specific error to the Gin context
        c.Error(ErrValidationFailed) 
        
        c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed. Title and Content must contain at least one visible character."})
        return
    }
    
    // Update the request struct with trimmed values
    req.Title = title
    req.Content = content

    // 3. Process Request
    newNote := h.Store.CreateNote(req)
    c.JSON(http.StatusCreated, newNote)
}

// DeleteNote godoc
// @Summary Delete a note by ID
// @Param id path string true "Note ID"
// @Success 204 "No Content"
// @Failure 404 {object} gin.H "Note not found"
// @Router /notes/{id} [delete]
func (h *Handler) DeleteNote(c *gin.Context) {
    id := c.Param("id")
    
    if err := h.Store.DeleteNote(id); err != nil {
        // Structured Logging & Error Handling
        if err == models.ErrNoteNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
            return
        }
        c.Error(err) // Log other unexpected errors
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete note"})
        return
    }

    // Standard practice for a successful DELETE with no body
    c.Status(http.StatusNoContent) 
}