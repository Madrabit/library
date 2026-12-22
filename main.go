package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		books := []Book{
			Book{Name: "Text1", Author: "AText1"},
			Book{Name: "Text2", Author: "AText2"}}
		w.Header().Set("Content-Type", "application/json")
		err := json.NewEncoder(w).Encode(books)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}

	})
	log.Fatal(http.ListenAndServe(":9090", nil))
}
