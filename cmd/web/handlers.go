package main

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/boalq/libfinale/internal/models"
)

var counter = 0

// View a single book entry in DB
func (app *application) view(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("title")

	err := app.model.Query(title)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprintf(w, "Title: %s \nAuthor: %s\nDescription: %s\nPublishing Year: %d",
		app.model.Book.Title,
		app.model.Book.Author,
		app.model.Book.Description,
		app.model.Book.PublishYear)
}

// A Mock Book Entry
func (app *application) createBookPost(w http.ResponseWriter, r *http.Request) {
	title := "Cant_Hurt_Me"
	desc := "About David Goggins Life and how to defy the odds"
	author := "David Goggins"
	publishyr := 2018

	err := app.model.Insert(title, desc, author, publishyr)
	if err != nil {
		switch {
		case errors.Is(err, models.NoEntryFound):
			http.NotFound(w, r)
		default:
			app.serverError(w, r, err)
		}
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/view/%s", title), http.StatusSeeOther)
}

// TODO VIEW ALL

// TODO: Implement delete with DB
func (app *application) delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprintf(w, "Deleted item ID: %v", id)
}
