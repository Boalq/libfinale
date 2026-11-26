package main

import (
	"flag"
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

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	app := &application{
		logger: logger,
	}

	app.logger.Info("Server currently running", "port", *addr)
	err := http.ListenAndServe(*addr, app.router())

	app.logger.Error("Big aua", "error", err)
	os.Exit(1)
}
