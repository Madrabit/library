package main

import (
	"encoding/json"
	"github.com/google/uuid"
	"log"
	"net/http"
	"time"
)

func main() {
	id1, err := uuid.NewRandom()
	if err != nil {
		log.Fatal("error generate uuid %w", err)
	}
	id2, err := uuid.NewRandom()
	if err != nil {
		log.Fatal("error generate uuid %w", err)
	}
	now := time.Now().UTC()
	books := []Book{
		{ID: id1, Name: "Text1", Author: "AText1", Year: 1990, CreatedAt: now, UpdatedAt: now},
		{ID: id2, Name: "Text2", Author: "AText2", Year: 2000, CreatedAt: now, UpdatedAt: now},
	}
	http.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(books)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

	})
	http.HandleFunc("GET /books/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		err := uuid.Validate(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var matchedId uuid.UUID
		var book Book
		for i, b := range books {
			id, err := uuid.Parse(id)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			if err != nil {
				return
			}
			if b.ID == id {
				matchedId = id
				book = books[i]
			}
		}

		if matchedId == uuid.Nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(book)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

	})
	log.Fatal(http.ListenAndServe(":9090", nil))
}
