package main

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Routing of all http urls with a mux
func (app *application) router(reg *prometheus.Registry) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /view/{title}", app.view)
	mux.HandleFunc("GET /viewall", app.viewall)
	mux.HandleFunc("POST /add", app.createBookPost)
	mux.HandleFunc("DELETE /delete/{title}", app.delete)
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	return mux
}
