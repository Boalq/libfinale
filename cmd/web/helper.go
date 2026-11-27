package main

import "net/http"

// Centralized Error handliong for the http handlers
func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		method = r.Method
		uri    = r.URL.RequestURI()
	)

	app.logger.Error(err.Error(), "method", method, "uri", uri)
	http.Error(w, err.Error(), http.StatusInternalServerError)
}