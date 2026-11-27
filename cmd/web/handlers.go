package main

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"

	"github.com/boalq/libfinale/internal/models"
)

// View a single book entry in DB
func (app *application) view(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("title")

	bk, err := app.model.Get(title)
	if err != nil {
		switch {
		case errors.Is(err, models.NoEntryFound):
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
	title := "Cant_Hurt_Me"
	desc := "About David Goggins Life and how to defy the odds"
	author := "David Goggins"
	publishyr := 2018

	err := app.model.Insert(title, desc, author, publishyr)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/view/%s", title), http.StatusSeeOther)
}

// View all existing books in DB
func (app *application) viewall(w http.ResponseWriter, r *http.Request) {
	booklist, err := app.model.QueryAll()
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	var buffer bytes.Buffer

	fmt.Fprintf(&buffer, "List of all Books:\nTotal of %d Books\n", len(booklist))

	fmt.Fprint(&buffer, "-----------\n")

	for _, book := range booklist {
		fmt.Fprintf(&buffer, "Title: %s | Description: %s | Author: %s | Publishing Year: %d\n",
			book.Title, book.Description, book.Author, book.PublishYear)
	}

	fmt.Fprint(&buffer, "-----------")

	fmt.Fprint(w, buffer.String())
}

// Delete book
func (app *application) delete(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("title")

	err := app.model.Delete(title)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	fmt.Fprintf(w, "%s is removed from libfinale", title)
}