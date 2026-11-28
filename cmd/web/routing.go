package main

import (
	"net/http"
)

// Routing of all http urls with a mux
func (app *application) router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /view/{title}", app.view)
	mux.HandleFunc("GET /viewall", app.viewall)
	mux.HandleFunc("POST /add", app.createBookPost)
	mux.HandleFunc("DELETE /delete/{title}", app.delete)

	return mux
}
