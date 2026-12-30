package main

import (
	"context"
	"fmt"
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

func dbConnection(connectionString string) (*pgxpool.Pool, error) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, connectionString)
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
	config, err := loadConfig()
	if err != nil {
		log.Fatal("load config: ", err)
	}
	pool, err := dbConnection(config.DatabaseURL)
	if err != nil {
		log.Fatal("database: ", err)
	}
	defer pool.Close()
	log.Println("connected to db")
	noteHandler := &NoteHandler{noteStore: NewNoteStore(pool)}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", ping)
	mux.HandleFunc("GET /notes", noteHandler.getNotes)
	mux.HandleFunc("GET /notes/{id}", noteHandler.getNote)
	mux.HandleFunc("POST /notes", noteHandler.createNote)
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.deleteNote)
	mux.HandleFunc("PUT /notes/{id}", noteHandler.updateNote)

	log.Printf("started on :%s", config.Port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", config.Port), logging(mux)))
}
