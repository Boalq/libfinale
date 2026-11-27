package main

import (
	"context"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/boalq/libfinale/internal/models"

	"github.com/jackc/pgx/v5"
)

type application struct {
	logger *slog.Logger
	model  *models.BookModel
}

func main() {
	addr := flag.String("addr", ":4040", "HTTP Port for (local)host")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	db, err := connectDB()
	if err != nil {
		log.Fatal(err)
	}

	app := &application{
		logger: logger,
		model:  &models.BookModel{DBconn: db},
	}

	//app.model.Insert("So good they can't ignore you", "A book about excellence", "Cal Newport", 2012)
	app.model.Query("Mastery")

	app.logger.Info("Server currently running", "port", *addr)
	err = http.ListenAndServe(*addr, app.router())

	app.logger.Error("Big aua", "error", err)
	os.Exit(1)
}

func connectDB() (*pgx.Conn, error) {
	conn, err := pgx.Connect(context.Background(), "postgres://b@localhost/libfinale")
	if err != nil {
		return nil, err
	}

	err = conn.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	return conn, nil
}
