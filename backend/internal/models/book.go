package models

import "time"

type Book struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Author    string    `json:"author"`
	Genre     string    `json:"genre"`
	Year      int       `json:"year"`
	Available bool      `json:"available"`
	CreatedAt time.Time `json:"created_at"`
}

type BookFilter struct {
	Title     string
	Author    string
	Genre     string
	Available *bool
}
