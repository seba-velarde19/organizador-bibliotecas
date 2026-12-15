package handler

import (
	"biblioteca/database"
	"biblioteca/internal/models"
	"biblioteca/internal/service"
	"biblioteca/internal/store"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	db, err := database.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	mux := http.NewServeMux()
	NewBookHandler(service.NewBookService(store.New(db))).RegisterRoutes(mux)
	srv := httptest.NewServer(CORS(mux))
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func expectStatus(t *testing.T, resp *http.Response, want int) {
	t.Helper()
	if resp.StatusCode != want {
		t.Fatalf("%s %s: status %d, esperaba %d", resp.Request.Method, resp.Request.URL, resp.StatusCode, want)
	}
}

func decodeBody[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestBooksCRUD(t *testing.T) {
	srv := newTestServer(t)
	base := srv.URL + "/api/books"

	resp := do(t, "GET", base, nil)
	expectStatus(t, resp, 200)
	if list := decodeBody[[]models.Book](t, resp); len(list) != 0 {
		t.Fatalf("esperaba lista vacía, obtuve %v", list)
	}

	resp = do(t, "POST", base, map[string]any{"title": "Ficciones", "author": "Borges", "genre": "Cuentos", "year": 1944})
	expectStatus(t, resp, 201)
	created := decodeBody[models.Book](t, resp)
	if created.ID == 0 || !created.Available || created.CreatedAt.IsZero() {
		t.Fatalf("libro creado inesperado: %+v", created)
	}
	if loc := resp.Header.Get("Location"); loc != "/api/books/1" {
		t.Fatalf("Location = %q", loc)
	}

	do(t, "POST", base, map[string]any{"title": "Rayuela", "author": "Cortázar", "available": false})

	resp = do(t, "GET", base+"/1", nil)
	expectStatus(t, resp, 200)
	if b := decodeBody[models.Book](t, resp); b.Title != "Ficciones" {
		t.Fatalf("título = %q", b.Title)
	}

	resp = do(t, "GET", base+"?author=borg", nil)
	if list := decodeBody[[]models.Book](t, resp); len(list) != 1 || list[0].Author != "Borges" {
		t.Fatalf("filtro por autor: %+v", list)
	}
	resp = do(t, "GET", base+"?available=false", nil)
	if list := decodeBody[[]models.Book](t, resp); len(list) != 1 || list[0].Title != "Rayuela" {
		t.Fatalf("filtro por disponibilidad: %+v", list)
	}
	resp = do(t, "GET", base+"?title=rayuela&exact=true", nil)
	expectStatus(t, resp, 200)

	resp = do(t, "PUT", base+"/1", map[string]any{"title": "Ficciones (ed. 1956)", "author": "Borges", "year": 1956})
	expectStatus(t, resp, 200)
	if b := decodeBody[models.Book](t, resp); b.Year != 1956 || b.Title != "Ficciones (ed. 1956)" {
		t.Fatalf("actualización: %+v", b)
	}

	resp = do(t, "PATCH", base+"/1/availability", map[string]any{"available": false})
	expectStatus(t, resp, 200)
	if b := decodeBody[models.Book](t, resp); b.Available {
		t.Fatal("el libro debería figurar prestado")
	}

	expectStatus(t, do(t, "DELETE", base+"/1", nil), 204)
	expectStatus(t, do(t, "GET", base+"/1", nil), 404)
	expectStatus(t, do(t, "DELETE", base+"/1", nil), 404)
}

func TestBooksErrors(t *testing.T) {
	srv := newTestServer(t)
	base := srv.URL + "/api/books"

	expectStatus(t, do(t, "POST", base, map[string]any{"title": "", "author": "X"}), 400)
	expectStatus(t, do(t, "POST", base, map[string]any{"title": "X", "author": "Y", "foo": 1}), 400)
	expectStatus(t, do(t, "GET", base+"/abc", nil), 400)
	expectStatus(t, do(t, "GET", base+"/42", nil), 404)
	expectStatus(t, do(t, "PUT", base+"/42", map[string]any{"title": "X", "author": "Y"}), 404)
	expectStatus(t, do(t, "PATCH", base+"/42/availability", map[string]any{}), 400)
	expectStatus(t, do(t, "GET", base+"?available=quizas", nil), 400)
	expectStatus(t, do(t, "GET", base+"?title=nada&exact=true", nil), 404)
	expectStatus(t, do(t, "OPTIONS", base, nil), 204)
	expectStatus(t, do(t, "GET", srv.URL+"/api/health", nil), 200)
}
