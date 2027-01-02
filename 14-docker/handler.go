package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type NoteHandler struct {
	noteStore *NoteStore
}

func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	log.Println("store:", err)
	http.Error(w, "internal error", http.StatusInternalServerError)
}

func getId(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, errors.New("id must be a number")
	}
	return id, nil
}

func (h *NoteHandler) getNotes(w http.ResponseWriter, r *http.Request) {
	notes, err := h.noteStore.List(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

func (h *NoteHandler) getNote(w http.ResponseWriter, r *http.Request) {
	id, err := getId(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	note, err := h.noteStore.Get(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(note)
}

type CreateNoteRequest struct {
	Title string `json:"title"`
}

func (h *NoteHandler) createNote(w http.ResponseWriter, r *http.Request) {
	var req CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Title) == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	newNote, err := h.noteStore.Create(r.Context(), req.Title)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newNote)
}

func (h *NoteHandler) deleteNote(w http.ResponseWriter, r *http.Request) {
	id, err := getId(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := h.noteStore.Delete(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type UpdateNoteRequest struct {
	Title string `json:"title"`
}

func (h *NoteHandler) updateNote(w http.ResponseWriter, r *http.Request) {
	var updateNoteRequest UpdateNoteRequest
	id, err := getId(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&updateNoteRequest); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(updateNoteRequest.Title) == "" {
		http.Error(w, "title can not be empty", http.StatusBadRequest)
		return
	}
	updatedNote, err := h.noteStore.Update(r.Context(), id, updateNoteRequest.Title)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedNote)
}
