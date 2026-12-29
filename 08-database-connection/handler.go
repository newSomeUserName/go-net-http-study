package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type NoteHandler struct {
	noteStore *NoteStore
}

func (h *NoteHandler) getNotes(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.noteStore.List())
}

func (h *NoteHandler) getNote(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")
	id, err := strconv.Atoi(strId)
	if err != nil {
		http.Error(w, "cannot convert "+strId+" to Int", http.StatusBadRequest)
		return
	}
	if note, isExists := h.noteStore.Get(id); isExists {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(note)
	} else {
		http.Error(w, "Not Found", http.StatusNotFound)
	}
}

type CreateNoteRequest struct {
	Title string `json:"title"`
}

func (h *NoteHandler) createNote(w http.ResponseWriter, r *http.Request) {
	var req CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	newNote := h.noteStore.Create(req.Title)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newNote)
}

func (h *NoteHandler) deleteNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "unable to convert string type to int", http.StatusBadRequest)
		return
	}

	if isFound := h.noteStore.Delete(id); isFound {
		w.WriteHeader(http.StatusNoContent)
		return
	} else {
		http.Error(w, "Not found", http.StatusNotFound)
	}
}

type UpdateNoteRequest struct {
	Title string `json:"title"`
}

func (h *NoteHandler) updateNote(w http.ResponseWriter, r *http.Request) {
	var updateNoteRequest UpdateNoteRequest
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&updateNoteRequest); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if updateNoteRequest.Title == "" {
		http.Error(w, "title can not be empty", http.StatusBadRequest)
		return
	}

	if updatedNote, isExists := h.noteStore.Update(id, updateNoteRequest.Title); isExists {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updatedNote)
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
}
