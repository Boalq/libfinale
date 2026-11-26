package main

import (
	"fmt"
	"net/http"
	"strconv"
)

var counter = 0

func (app *application) view(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprintf(w, "Requested ID: %v", id)
}

func (app *application) add(w http.ResponseWriter, r *http.Request) {
	counter++
	id := counter

	fmt.Fprintf(w, "Added with the ID: %v", id)
}

func (app *application) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprintf(w, "Deleted item ID: %v", id)
}
