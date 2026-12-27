package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/boalq/libfinale/internal/models"
)

// View a single book entry in DB
func (app *application) view(w http.ResponseWriter, r *http.Request) {
	app.metric.RequestCounter.Inc()
	title := r.PathValue("title")

	bk, err := app.model.Get(title)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrEntryFound):
			http.NotFound(w, r)
		default:
			app.serverError(w, r, err)
		}
		return
	}

	fmt.Fprintf(w, "Title: %s \nAuthor: %s\nDescription: %s\nPublishing Year: %d",
		bk.Title,
		bk.Author,
		bk.Description,
		bk.PublishYear)
}

// A Mock Book Entry
func (app *application) createBookPost(w http.ResponseWriter, r *http.Request) {
	app.metric.RequestCounter.Inc()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	input, err := app.encodeJSON(body)
	if err != nil {
		app.clientError(w, r, err, http.StatusBadRequest)
		return
	}

	err = app.model.Insert(input)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/view/%s", input.Title), http.StatusSeeOther)
}

// View all existing books in DB
func (app *application) viewall(w http.ResponseWriter, r *http.Request) {
	app.metric.RequestCounter.Inc()
	booklist, err := app.model.QueryAll()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprint(w, app.listBooks(booklist))
}

// Delete book
func (app *application) delete(w http.ResponseWriter, r *http.Request) {
	app.metric.RequestCounter.Inc()
	title := r.PathValue("title")

	err := app.model.Delete(title)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprintf(w, "%s is removed from libfinale", title)
}
