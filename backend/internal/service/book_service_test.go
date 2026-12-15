package service

import (
	"biblioteca/internal/models"
	"biblioteca/internal/store"
	"errors"
	"testing"
)

type fakeStore struct {
	books  map[int]*models.Book
	nextID int
}

func newFakeStore() *fakeStore { return &fakeStore{books: map[int]*models.Book{}, nextID: 1} }

func (f *fakeStore) GetAll(models.BookFilter) ([]*models.Book, error) {
	out := []*models.Book{}
	for _, b := range f.books {
		out = append(out, b)
	}
	return out, nil
}
func (f *fakeStore) GetByID(id int) (*models.Book, error) {
	if b, ok := f.books[id]; ok {
		c := *b
		return &c, nil
	}
	return nil, store.ErrNotFound
}
func (f *fakeStore) GetByTitle(title string) (*models.Book, error) {
	for _, b := range f.books {
		if b.Title == title {
			return b, nil
		}
	}
	return nil, store.ErrNotFound
}
func (f *fakeStore) AddBook(b *models.Book) (*models.Book, error) {
	b.ID = f.nextID
	f.nextID++
	f.books[b.ID] = b
	return b, nil
}
func (f *fakeStore) UpdateBook(id int, b *models.Book) (*models.Book, error) {
	if _, ok := f.books[id]; !ok {
		return nil, store.ErrNotFound
	}
	b.ID = id
	f.books[id] = b
	return b, nil
}
func (f *fakeStore) DeleteBook(id int) error {
	if _, ok := f.books[id]; !ok {
		return store.ErrNotFound
	}
	delete(f.books, id)
	return nil
}

func TestAddBookValidation(t *testing.T) {
	s := NewBookService(newFakeStore())
	cases := map[string]models.Book{
		"sin título":   {Author: "Borges"},
		"sin autor":    {Title: "Ficciones"},
		"solo espacio": {Title: "   ", Author: "Borges"},
		"año negativo": {Title: "X", Author: "Y", Year: -1},
		"año futuro":   {Title: "X", Author: "Y", Year: 9999},
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := s.AddBook(b); !errors.Is(err, ErrValidation) {
				t.Fatalf("esperaba ErrValidation, obtuve %v", err)
			}
		})
	}
}

func TestAddBookTrimsFields(t *testing.T) {
	s := NewBookService(newFakeStore())
	b, err := s.AddBook(models.Book{Title: "  Rayuela ", Author: " Cortázar  ", Year: 1963})
	if err != nil {
		t.Fatal(err)
	}
	if b.Title != "Rayuela" || b.Author != "Cortázar" {
		t.Fatalf("campos sin normalizar: %+v", b)
	}
}

func TestSetAvailability(t *testing.T) {
	s := NewBookService(newFakeStore())
	b, _ := s.AddBook(models.Book{Title: "El túnel", Author: "Sabato", Available: true})

	got, err := s.SetAvailability(b.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if got.Available || got.Title != "El túnel" {
		t.Fatalf("resultado inesperado: %+v", got)
	}
	if _, err := s.SetAvailability(999, true); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound, obtuve %v", err)
	}
}
