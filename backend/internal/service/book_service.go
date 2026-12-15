package service

import (
	"biblioteca/internal/models"
	"biblioteca/internal/store"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrValidation = errors.New("validation error")

type Service struct {
	store store.Store
}

func NewBookService(store store.Store) *Service {
	return &Service{store: store}
}

func (s *Service) GetAllBooks(filter models.BookFilter) ([]*models.Book, error) {
	return s.store.GetAll(filter)
}

func (s *Service) GetBook(id int) (*models.Book, error) {
	return s.store.GetByID(id)
}

func (s *Service) GetBookByTitle(title string) (*models.Book, error) {
	return s.store.GetByTitle(strings.TrimSpace(title))
}

func (s *Service) AddBook(book models.Book) (*models.Book, error) {
	if err := validate(&book); err != nil {
		return nil, err
	}
	return s.store.AddBook(&book)
}

func (s *Service) UpdateBook(id int, book models.Book) (*models.Book, error) {
	if err := validate(&book); err != nil {
		return nil, err
	}
	return s.store.UpdateBook(id, &book)
}

func (s *Service) SetAvailability(id int, available bool) (*models.Book, error) {
	book, err := s.store.GetByID(id)
	if err != nil {
		return nil, err
	}
	book.Available = available
	return s.store.UpdateBook(id, book)
}

func (s *Service) DeleteBook(id int) error {
	return s.store.DeleteBook(id)
}

func validate(book *models.Book) error {
	book.Title = strings.TrimSpace(book.Title)
	book.Author = strings.TrimSpace(book.Author)
	book.Genre = strings.TrimSpace(book.Genre)

	if book.Title == "" {
		return fmt.Errorf("%w: book title is empty", ErrValidation)
	}
	if book.Author == "" {
		return fmt.Errorf("%w: book author is empty", ErrValidation)
	}
	if len(book.Title) > 255 || len(book.Author) > 255 || len(book.Genre) > 100 {
		return fmt.Errorf("%w: field too long", ErrValidation)
	}
	if book.Year < 0 || book.Year > time.Now().Year()+1 {
		return fmt.Errorf("%w: invalid year", ErrValidation)
	}
	return nil
}
