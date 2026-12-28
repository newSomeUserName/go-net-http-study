package main

import (
	"log"
	"net/http"
	"time"
)

func ping(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("pong"))
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Println(r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	var noteHandler *NoteHandler = &NoteHandler{noteStore: NewNoteStore()}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /ping", ping)
	mux.HandleFunc("GET /notes", noteHandler.getNotes)
	mux.HandleFunc("GET /notes/{id}", noteHandler.getNote)
	mux.HandleFunc("POST /notes", noteHandler.createNote)
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.deleteNote)
	mux.HandleFunc("PUT /notes/{id}", noteHandler.updateNote)

	log.Println("started on :8080")
	log.Fatal(http.ListenAndServe(":8080", logging(mux)))
}
