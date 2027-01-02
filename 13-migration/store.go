package main

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Note struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}

type NoteStore struct {
	pool *pgxpool.Pool
}

func NewNoteStore(pool *pgxpool.Pool) *NoteStore {
	return &NoteStore{pool: pool}
}

var ErrNotFound error = errors.New("note not found")

func (s *NoteStore) List(ctx context.Context) ([]Note, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, title FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	notes := make([]Note, 0)
	for rows.Next() {
		note := Note{}
		if err := rows.Scan(&note.Id, &note.Title); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}

func (s *NoteStore) Get(ctx context.Context, id int) (Note, error) {
	var note Note
	row := s.pool.QueryRow(ctx, "SELECT id, title FROM notes WHERE id = $1", id)
	err := row.Scan(&note.Id, &note.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, err
	}
	return note, nil
}
func (s *NoteStore) Create(ctx context.Context, title string) (Note, error) {
	var createdNote Note
	row := s.pool.QueryRow(ctx, "INSERT INTO notes (title) VALUES ($1) RETURNING id, title", title)
	err := row.Scan(&createdNote.Id, &createdNote.Title)
	if err != nil {
		return Note{}, err
	}
	return createdNote, nil
}
func (s *NoteStore) Update(ctx context.Context, id int, title string) (Note, error) {
	var updatedNote Note
	row := s.pool.QueryRow(ctx, "UPDATE notes SET title = $1 WHERE id = $2 RETURNING id, title", title, id)
	err := row.Scan(&updatedNote.Id, &updatedNote.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, err
	}
	return updatedNote, nil
}
func (s *NoteStore) Delete(ctx context.Context, id int) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM notes WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
