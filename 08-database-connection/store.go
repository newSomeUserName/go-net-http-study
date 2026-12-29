package main

import (
	"slices"
	"sync"
)

type Note struct {
	Id    int    `json:"id"`
	Title string `json:"title"`
}

type NoteStore struct {
	mu     sync.Mutex
	notes  []Note
	nextId int
}

func NewNoteStore() *NoteStore {
	return &NoteStore{notes: []Note{}, nextId: 1}
}

func (s *NoteStore) List() []Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.notes)
}

func (s *NoteStore) Get(id int) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, note := range s.notes {
		if note.Id == id {
			return note, true
		}
	}
	return Note{}, false
}
func (s *NoteStore) Create(title string) Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	createdNote := Note{Id: s.nextId, Title: title}
	s.nextId++
	s.notes = append(s.notes, createdNote)
	return createdNote
}
func (s *NoteStore) Update(id int, title string) (Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, note := range s.notes {
		if note.Id == id {
			s.notes[i].Title = title
			return s.notes[i], true
		}
	}
	return Note{}, false
}
func (s *NoteStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, note := range s.notes {
		if note.Id == id {
			s.notes = slices.Delete(s.notes, i, i+1)
			return true
		}
	}
	return false
}
