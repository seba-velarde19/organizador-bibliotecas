# organizador-bibliotecas

App con backend en Go para gestionar los libros de una biblioteca: alta, baja, edición, búsqueda y préstamo/devolución. Incluye un front web básico (HTML/CSS/JS sin dependencias) que sirve el mismo backend.

## Requisitos

- [Go 1.25.9](https://go.dev/dl/) o superior.

No hace falta instalar ninguna base de datos: usa **SQLite** con un driver en Go puro (`modernc.org/sqlite`), sin CGO. El archivo de la base se crea solo la primera vez.

## Cómo correrlo

```bash
cd backend
go run ./cmd/api
```

Abrí <http://localhost:8080> para usar el front, o pegale directo a la API en <http://localhost:8080/api/books>.

La primera vez se crea `backend/biblioteca.db` con algunos libros de ejemplo (`database/seed.sql`). Para empezar de cero, borrá ese archivo.

### Compilar un binario

```bash
cd backend
go build -o bin/biblioteca ./cmd/api
./bin/biblioteca
```

### Tests

```bash
cd backend
go test ./...
```

### Configuración (variables de entorno)

| Variable       | Por defecto     | Descripción                                                  |
|----------------|-----------------|--------------------------------------------------------------|
| `PORT`         | `8080`          | Puerto HTTP.                                                 |
| `DB_PATH`      | `biblioteca.db` | Ruta del archivo SQLite.                                     |
| `FRONTEND_DIR` | `../frontend`   | Carpeta del front. Vacía (`FRONTEND_DIR=`) sirve solo la API. |
| `SEED`         | `true`          | Carga los datos de ejemplo si la base está vacía.            |

Ejemplo: `PORT=3000 DB_PATH=/tmp/libros.db go run ./cmd/api`

## API

Todas las respuestas son JSON. Los errores tienen la forma `{"error": "mensaje"}`.

| Método   | Ruta                              | Descripción                                    |
|----------|-----------------------------------|------------------------------------------------|
| `GET`    | `/api/health`                     | Estado del servicio.                           |
| `GET`    | `/api/books`                      | Lista libros (ver filtros abajo).              |
| `GET`    | `/api/books/{id}`                 | Obtiene un libro.                              |
| `POST`   | `/api/books`                      | Crea un libro → `201`.                         |
| `PUT`    | `/api/books/{id}`                 | Reemplaza los datos de un libro.               |
| `PATCH`  | `/api/books/{id}/availability`    | Presta o devuelve: `{"available": false}`.     |
| `DELETE` | `/api/books/{id}`                 | Borra un libro → `204`.                        |

**Filtros de `GET /api/books`** (combinables):

- `title`: búsqueda parcial por título, sin distinguir mayúsculas.
- `author`: búsqueda parcial por autor.
- `genre`: género exacto.
- `available`: `true` o `false`.
- `title=...&exact=true`: devuelve un único libro con ese título exacto (o `404`).

**Cuerpo de `POST` / `PUT`:**

```json
{
  "title": "Ficciones",
  "author": "Jorge Luis Borges",
  "genre": "Cuentos",
  "year": 1944,
  "available": true
}
```

`title` y `author` son obligatorios; `available` vale `true` si no se envía.

**Códigos:** `400` datos inválidos, `404` libro inexistente, `500` error interno.

### Ejemplos con curl

```bash
curl http://localhost:8080/api/books?author=borges
```

```bash
curl -X POST http://localhost:8080/api/books -H "Content-Type: application/json" -d '{"title":"El Aleph","author":"Jorge Luis Borges","year":1949}'
```

```bash
curl -X PATCH http://localhost:8080/api/books/1/availability -H "Content-Type: application/json" -d '{"available":false}'
```

```bash
curl -X DELETE http://localhost:8080/api/books/1
```

## Estructura

```
backend/
├── cmd/api/main.go            # Punto de entrada: config, wiring, servidor HTTP
├── database/
│   ├── database.go            # Abre SQLite y aplica esquema/seed (embebidos)
│   ├── schema.sql
│   └── seed.sql
└── internal/
    ├── config/                # Variables de entorno
    ├── models/                # Book y BookFilter
    ├── store/                 # Acceso a datos (SQL)
    ├── service/               # Reglas de negocio y validaciones
    └── handler/               # Endpoints HTTP y middlewares (logs, CORS, recover)
frontend/
├── index.html
├── styles.css
└── app.js
```
