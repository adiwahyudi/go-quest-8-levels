package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

const PORT = "8080"
const TOKEN = "secret"

type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year,omitempty"`
}

var (
	books = []Book{
		{ID: "1", Title: "The Go Programming Language", Author: "Alan Donovan", Year: 2015},
	}
	nextID = 2
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func find(id string) int {
	for i, b := range books {
		if b.ID == id {
			return i
		}
	}
	return -1
}

func main() {
	mux := http.NewServeMux()

	// Level 1
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]bool{"success": true})
	})

	// Level 2
	mux.HandleFunc("POST /echo", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write(body)
	})

	// Level 3
	mux.HandleFunc("POST /books", func(w http.ResponseWriter, r *http.Request) {
		var b Book
		err := json.NewDecoder(r.Body).Decode(&b)
		// Level 7
		if err != nil || b.Title == "" || b.Author == "" {
			writeError(w, 400, "title and author are required")
			return
		}
		b.ID = strconv.Itoa(nextID)
		nextID++
		books = append(books, b)
		writeJSON(w, 201, b)
	})

	// Level 3
	mux.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		// Level 5
		if r.Header.Get("Authorization") != "Bearer "+TOKEN {
			writeError(w, 401, "unauthorized")
			return
		}

		author := r.URL.Query().Get("author")
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

		result := []Book{}
		for _, b := range books {
			if author == "" || strings.EqualFold(b.Author, author) {
				result = append(result, b)
			}
		}

		if page > 0 && limit > 0 {
			start := min((page-1)*limit, len(result))
			end := min(start+limit, len(result))
			result = result[start:end]
		}
		writeJSON(w, 200, result)
	})

	// Level 3
	mux.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		i := find(r.PathValue("id"))
		// Level 7
		if i == -1 {
			writeError(w, 404, "book not found")
			return
		}
		writeJSON(w, 200, books[i])
	})

	// Level 4
	mux.HandleFunc("PUT /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		i := find(r.PathValue("id"))
		if i == -1 {
			writeError(w, 404, "book not found")
			return
		}
		var b Book
		if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
			writeError(w, 400, "invalid JSON")
			return
		}
		if b.Title != "" {
			books[i].Title = b.Title
		}
		if b.Author != "" {
			books[i].Author = b.Author
		}
		if b.Year != 0 {
			books[i].Year = b.Year
		}
		writeJSON(w, 200, books[i])
	})

	// Level 4
	mux.HandleFunc("DELETE /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		i := find(r.PathValue("id"))
		if i == -1 {
			writeError(w, 404, "book not found")
			return
		}
		books = append(books[:i], books[i+1:]...)
		w.WriteHeader(204)
	})

	// Level 5
	mux.HandleFunc("POST /auth/token", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		json.NewDecoder(r.Body).Decode(&body)

		if body.Username != "admin" || body.Password != "password" {
			writeError(w, 401, "invalid credentials")
			return
		}
		writeJSON(w, 200, map[string]string{"token": TOKEN})
	})

	log.Println("listening on :" + PORT)
	log.Fatal(http.ListenAndServe(":"+PORT, mux))
}
