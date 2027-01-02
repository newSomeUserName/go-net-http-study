package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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

func registerNoteHandlerMux(mux *http.ServeMux, noteHandler *NoteHandler) {
	mux.HandleFunc("GET /notes", noteHandler.getNotes)
	mux.HandleFunc("GET /notes/{id}", noteHandler.getNote)
	mux.HandleFunc("POST /notes", noteHandler.createNote)
	mux.HandleFunc("DELETE /notes/{id}", noteHandler.deleteNote)
	mux.HandleFunc("PUT /notes/{id}", noteHandler.updateNote)
}
func newRouter(noteHandler *NoteHandler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", ping)
	registerNoteHandlerMux(mux, noteHandler)
	return mux
}

func createServer(mux http.Handler, port string) *http.Server {
	return &http.Server{
		Addr:              fmt.Sprintf(":%s", port),
		Handler:           logging(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func serve(srv *http.Server) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()
	log.Printf("started on %s", srv.Addr)

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		stop() //if we exec here stop(), than ctrl+c command could be executed again and we will lost graceful shutdown
		log.Println("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Println("server stopped")
	return nil
}

func run() error {
	config, err := loadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	pool, err := dbConnection(config.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()

	if err = migrate(context.Background(), pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	mux := newRouter(&NoteHandler{noteStore: NewNoteStore(pool)})
	return serve(createServer(mux, config.Port))
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
