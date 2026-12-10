package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

type item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func main() {
	dsn := "postgres://app:" + os.Getenv("DB_PASSWORD") + "@app-db:5432/appdb?sslmode=disable&connect_timeout=4"
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.QueryContext(r.Context(), "SELECT id, name FROM items ORDER BY id")
		if err != nil {
			http.Error(w, "Database unavailable", http.StatusServiceUnavailable)
			return
		}
		defer rows.Close()

		items := []item{}
		for rows.Next() {
			var entry item
			if err := rows.Scan(&entry.ID, &entry.Name); err != nil {
				http.Error(w, "Query failed", http.StatusInternalServerError)
				return
			}
			items = append(items, entry)
		}
		if rows.Err() != nil {
			http.Error(w, "Query interrupted", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(items); err != nil {
			log.Printf("encode items response: %v", err)
		}
	})
	mux.Handle("/", http.FileServer(http.Dir("/static")))

	server := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
