package models

import "errors"

// Note struct representing a single note item.
type Note struct {
    ID      string `json:"id"`
    Title   string `json:"title" binding:"required"`
    Content string `json:"content" binding:"required"`
}

// Request struct for POST/PUT requests
type CreateNoteRequest struct {
    Title   string `json:"title" binding:"required"`
    Content string `json:"content" binding:"required"`
}

// Custom Errors
var (
    ErrNoteNotFound = errors.New("note not found")
)