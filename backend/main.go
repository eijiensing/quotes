package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "app.db") // creates app.db in the backend folder
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS quote (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			text TEXT NOT NULL
		)
	`)
	if err != nil {
		log.Fatal(err)
	}

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	api := chi.NewRouter()
	api.Use(middleware.Logger)
	api.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})
	api.Get("/quote", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, text FROM quote")
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer rows.Close()

		var quotes []string
		for rows.Next() {
			var id int
			var text string
			if err := rows.Scan(&id, &text); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			quotes = append(quotes, text)
		}

		for _, q := range quotes {
			w.Write([]byte(q + "\n"))
		}
	})

	api.Post("/quote", func(w http.ResponseWriter, r *http.Request) {
		text := r.URL.Query().Get("text")
		if text == "" {
			http.Error(w, "text query parameter required", 400)
			return
		}
		_, err := db.Exec("INSERT INTO quote (text) VALUES (?)", text)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		w.Write([]byte("ok"))
	})

	r.Mount("/api", api)

	fmt.Println("Started listening on localhost:5000/api")
	http.ListenAndServe(":5000", r)
}
