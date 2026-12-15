package handler

import (
	"biblioteca/internal/models"
	"biblioteca/internal/service"
	"biblioteca/internal/store"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type BookHandler struct {
	service *service.Service
}

func NewBookHandler(service *service.Service) *BookHandler {
	return &BookHandler{service: service}
}

type bookRequest struct {
	Title     string `json:"title"`
	Author    string `json:"author"`
	Genre     string `json:"genre"`
	Year      int    `json:"year"`
	Available *bool  `json:"available"`
}

func (r bookRequest) toBook() models.Book {
	available := true
	if r.Available != nil {
		available = *r.Available
	}
	return models.Book{Title: r.Title, Author: r.Author, Genre: r.Genre, Year: r.Year, Available: available}
}

func (h *BookHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/books", h.listBooks)
	mux.HandleFunc("POST /api/books", h.createBook)
	mux.HandleFunc("GET /api/books/{id}", h.getBook)
	mux.HandleFunc("PUT /api/books/{id}", h.updateBook)
	mux.HandleFunc("PATCH /api/books/{id}/availability", h.setAvailability)
	mux.HandleFunc("DELETE /api/books/{id}", h.deleteBook)
}

func (h *BookHandler) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *BookHandler) listBooks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	if q.Get("exact") == "true" && q.Get("title") != "" {
		book, err := h.service.GetBookByTitle(q.Get("title"))
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, book)
		return
	}

	filter := models.BookFilter{
		Title:  q.Get("title"),
		Author: q.Get("author"),
		Genre:  q.Get("genre"),
	}
	if v := q.Get("available"); v != "" {
		available, err := strconv.ParseBool(v)
		if err != nil {
			writeMessage(w, http.StatusBadRequest, "available must be true or false")
			return
		}
		filter.Available = &available
	}

	books, err := h.service.GetAllBooks(filter)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, books)
}

func (h *BookHandler) getBook(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	book, err := h.service.GetBook(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (h *BookHandler) createBook(w http.ResponseWriter, r *http.Request) {
	var req bookRequest
	if !decode(w, r, &req) {
		return
	}
	created, err := h.service.AddBook(req.toBook())
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Location", "/api/books/"+strconv.Itoa(created.ID))
	writeJSON(w, http.StatusCreated, created)
}

func (h *BookHandler) updateBook(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req bookRequest
	if !decode(w, r, &req) {
		return
	}
	updated, err := h.service.UpdateBook(id, req.toBook())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *BookHandler) setAvailability(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req struct {
		Available *bool `json:"available"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Available == nil {
		writeMessage(w, http.StatusBadRequest, "field available is required")
		return
	}
	book, err := h.service.SetAvailability(id, *req.Available)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, book)
}

func (h *BookHandler) deleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteBook(id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeMessage(w, http.StatusBadRequest, "invalid book id")
		return 0, false
	}
	return id, true
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeMessage(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeMessage(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeMessage(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrValidation):
		writeMessage(w, http.StatusBadRequest, err.Error())
	default:
		log.Printf("internal error: %v", err)
		writeMessage(w, http.StatusInternalServerError, "internal server error")
	}
}
