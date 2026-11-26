package main

import (
	"fmt"
	"net/http"
)

var counter = 0

func view(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	fmt.Fprintf(w, "Requested ID: %v", id)
}

func add(w http.ResponseWriter, r *http.Request) {
	counter++
	id := counter

	fmt.Fprintf(w, "Added with the ID: %v", id)
}

func delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	fmt.Fprintf(w, "Deleted item ID: %v", id)
}
