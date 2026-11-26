package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

type application struct {
	logger *slog.Logger
}

func main() {
	addr := flag.String("addr", ":4040", "HTTP Port for (local)host")
	flag.Parse()

	fmt.Println("Hello World!")

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	app := application{
		logger: logger,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /view/{id}", view)
	mux.HandleFunc("POST /add", add)
	mux.HandleFunc("/delete/{id}", delete)

	app.logger.Info("Server currently running", "port", *addr)
	err := http.ListenAndServe(*addr, mux)

	app.logger.Error("Big aua", "error", err)
	os.Exit(1)
}