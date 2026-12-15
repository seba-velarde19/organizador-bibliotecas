package store

import (
	"biblioteca/internal/models"
	"database/sql"
	"errors"
	"strings"
)

var ErrNotFound = errors.New("book not found")

type Store interface {
	GetAll(filter models.BookFilter) ([]*models.Book, error)
	GetByID(id int) (*models.Book, error)
	GetByTitle(title string) (*models.Book, error)
	AddBook(book *models.Book) (*models.Book, error)
	UpdateBook(id int, book *models.Book) (*models.Book, error)
	DeleteBook(id int) error
}

type store struct {
	db *sql.DB
}

func New(db *sql.DB) Store {
	return &store{db: db}
}

const selectBook = "SELECT id, title, author, genre, year, available, created_at FROM books"

type scanner interface {
	Scan(dest ...any) error
}

func scanBook(row scanner) (*models.Book, error) {
	book := &models.Book{}
	err := row.Scan(&book.ID, &book.Title, &book.Author, &book.Genre, &book.Year, &book.Available, &book.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return book, nil
}

func (s *store) GetAll(filter models.BookFilter) ([]*models.Book, error) {
	var conds []string
	var args []any
	if filter.Title != "" {
		conds = append(conds, "title LIKE ? COLLATE NOCASE")
		args = append(args, "%"+filter.Title+"%")
	}
	if filter.Author != "" {
		conds = append(conds, "author LIKE ? COLLATE NOCASE")
		args = append(args, "%"+filter.Author+"%")
	}
	if filter.Genre != "" {
		conds = append(conds, "genre = ? COLLATE NOCASE")
		args = append(args, filter.Genre)
	}
	if filter.Available != nil {
		conds = append(conds, "available = ?")
		args = append(args, *filter.Available)
	}

	query := selectBook
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY id"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	books := []*models.Book{}
	for rows.Next() {
		book, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, rows.Err()
}

func (s *store) GetByID(id int) (*models.Book, error) {
	return scanBook(s.db.QueryRow(selectBook+" WHERE id = ?", id))
}

func (s *store) GetByTitle(title string) (*models.Book, error) {
	return scanBook(s.db.QueryRow(selectBook+" WHERE title = ? COLLATE NOCASE LIMIT 1", title))
}

func (s *store) AddBook(book *models.Book) (*models.Book, error) {
	query := "INSERT INTO books (title, author, genre, year, available) VALUES (?, ?, ?, ?, ?)"
	result, err := s.db.Exec(query, book.Title, book.Author, book.Genre, book.Year, book.Available)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetByID(int(id))
}

func (s *store) UpdateBook(id int, book *models.Book) (*models.Book, error) {
	query := "UPDATE books SET title = ?, author = ?, genre = ?, year = ?, available = ? WHERE id = ?"
	result, err := s.db.Exec(query, book.Title, book.Author, book.Genre, book.Year, book.Available, id)
	if err != nil {
		return nil, err
	}
	if n, err := result.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetByID(id)
}

func (s *store) DeleteBook(id int) error {
	result, err := s.db.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
