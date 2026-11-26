package main

import (
	"net/http"
)

func (app *application) router() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /view/{id}", app.view)
	mux.HandleFunc("POST /add", app.add)
	mux.HandleFunc("/delete/{id}", app.delete)

	return mux
}
