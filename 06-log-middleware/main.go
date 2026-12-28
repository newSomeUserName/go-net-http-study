package main

import (
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
)

type Note struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}

var notes = []Note{
	{Id: 1, Title: "GO is cool"},
	{Id: 2, Title: "I like backend"},
	{Id: 3, Title: "The weather today is GREAT"},
}

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("pong"))
}

var mu sync.Mutex
var currentId int = 4

func getNotes(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notes)
}

func getNote(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")

	id, err := strconv.Atoi(strId)
	if err != nil {
		http.Error(w, "cannot convert "+strId+" to Int", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for _, note := range notes {
		if note.Id == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(note)
			return
		}
	}
	http.Error(w, "Not Found", http.StatusNotFound)
}

type CreateNoteRequest struct {
	Title string `json:"title"`
}

func createNote(w http.ResponseWriter, r *http.Request) {
	var req CreateNoteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	newNote := Note{Id: currentId, Title: req.Title}
	currentId++
	notes = append(notes, newNote)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newNote)
}

func deleteNote(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "unable to convert string type to int", http.StatusBadRequest)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	for i, note := range notes {
		if note.Id == id {
			notes = slices.Delete(notes, i, i+1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "Not found", http.StatusNotFound)
}

type UpdateNoteRequest struct {
	Title string `json:"title"`
}

func updateNote(w http.ResponseWriter, r *http.Request) {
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

	mu.Lock()
	defer mu.Unlock()

	for i, note := range notes {
		if note.Id == id {
			notes[i].Title = updateNoteRequest.Title
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(notes[i])
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Println(r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", ping)
	mux.HandleFunc("GET /notes", getNotes)
	mux.HandleFunc("GET /notes/{id}", getNote)
	mux.HandleFunc("POST /notes", createNote)
	mux.HandleFunc("DELETE /notes/{id}", deleteNote)
	mux.HandleFunc("PUT /notes/{id}", updateNote)

	log.Println("started on :8080")
	log.Fatal(http.ListenAndServe(":8080", logging(mux)))
}
