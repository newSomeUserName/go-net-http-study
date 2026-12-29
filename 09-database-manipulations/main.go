package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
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

func dbConnection() (*pgxpool.Pool, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://postgres:secret@localhost:5433/notes")
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func main() {

	pool, err := dbConnection()
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	log.Println("connected to db")
	var noteHandler *NoteHandler = &NoteHandler{noteStore: NewNoteStore(pool)}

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
