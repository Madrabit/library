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
		log.Fatal("error generate uuid")
	}
	id2, err := uuid.NewRandom()
	if err != nil {
		log.Fatal("error generate uuid")
	}
	http.HandleFunc("GET /books", func(w http.ResponseWriter, r *http.Request) {
		books := []Book{
			{ID: id1, Name: "Text1", Author: "AText1", CreatedAt: time.Now().UTC()},
			{ID: id2, Name: "Text2", Author: "AText2", CreatedAt: time.Now().UTC()},
		}
		w.Header().Set("Content-Type", "application/json")
		err = json.NewEncoder(w).Encode(books)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

	})
	log.Fatal(http.ListenAndServe(":9090", nil))
}
