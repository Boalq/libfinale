package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"

	"github.com/boalq/libfinale/internal/models"
)

// Centralized Error handliong for the http handlers
func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

func (app *application) clientError(w http.ResponseWriter, r *http.Request, err error, code int) {
	app.logger.Error(err.Error())
	http.Error(w, err.Error(), code)
}

// Helper function to build a string of x list of books
func (app *application) listBooks(booklist []models.Book) string {
	var buffer bytes.Buffer

	fmt.Fprintf(&buffer, "List of all Books:\nTotal of %d Books\n", len(booklist))

	fmt.Fprint(&buffer, "-----------\n")

	for _, book := range booklist {
		fmt.Fprintf(&buffer, "Title: %s | Description: %s | Author: %s | Publishing Year: %d\n",
			book.Title, book.Description, book.Author, book.PublishYear)
	}

	fmt.Fprint(&buffer, "-----------")

	return buffer.String()
}

func (app *application) encodeJSON(in []byte) (models.Book, error) {
	var bk models.Book

	err := json.Unmarshal(in, &bk)
	if err != nil {
		return models.Book{}, err
	}

	if bk.Title == "" || bk.Author == "" || bk.PublishYear < 1 {
		return models.Book{}, models.ErrInvalidInput
	}

	bk.Title = strings.ReplaceAll(bk.Title, " ", "_")
	return bk, nil
}
