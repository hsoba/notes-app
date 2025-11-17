package data

import (
    "crypto/rand"
    "encoding/base64"
    "errors"
    "sync"

    "notes-app/shared/models" // Assuming the note model is here
)

// Define custom errors
var (
    ErrNoteNotFound = errors.New("note not found")
)

// Store holds the in-memory map and a mutex for thread safety.
type Store struct {
    notes map[string]models.Note
    mu    sync.RWMutex
}

// NewStore initializes and returns a new data store.
func NewStore() *Store {
    return &Store{
        notes: make(map[string]models.Note),
    }
}

// CreateNote adds a new note to the store.
func (s *Store) CreateNote(n models.CreateNoteRequest) models.Note {
    s.mu.Lock()
    defer s.mu.Unlock()

    // Generate a unique ID (e.g., a short, random string)
    b := make([]byte, 8)
    rand.Read(b)
    id := base64.RawURLEncoding.EncodeToString(b)
    
    newNote := models.Note{
        ID:      id,
        Title:   n.Title,
        Content: n.Content,
    }

    s.notes[id] = newNote
    return newNote
}

// GetAllNotes returns a slice of all notes.
func (s *Store) GetAllNotes() []models.Note {
    s.mu.RLock()
    defer s.mu.RUnlock()

    // Convert map to slice
    notesSlice := make([]models.Note, 0, len(s.notes))
    for _, n := range s.notes {
        notesSlice = append(notesSlice, n)
    }
    return notesSlice
}

// DeleteNote removes a note by ID.
func (s *Store) DeleteNote(id string) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    if _, ok := s.notes[id]; !ok {
        // Return the *shared* error constant
        return models.ErrNoteNotFound 
    }
    delete(s.notes, id)
    return nil
}