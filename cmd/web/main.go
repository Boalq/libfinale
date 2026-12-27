package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/boalq/libfinale/internal/metrics"
	"github.com/boalq/libfinale/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

type application struct {
	logger *slog.Logger
	model  *models.BookModel
	metric metrics.Metrics
}

func main() {
	addr := flag.String("addr", ":4040", "HTTP Port for (local)host")
	user := flag.String("dbuser", "b", "Postgres role login name")
	host := flag.String("dbhost", "localhost", "Postgres Host IP")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{}))

	db, err := connectDB(*user, *host)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	defer db.Close()

	reg := prometheus.NewRegistry()
	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)

	app := &application{
		logger: logger,
		model:  &models.BookModel{DBconn: db},
		metric: *metrics.NewMetrics(reg),
	}

	app.logger.Info("Server currently running", "port", *addr)
	err = http.ListenAndServe(*addr, app.router(reg))

	app.logger.Error(err.Error())
	os.Exit(1)
}

// Connecting to DB & Checking the connection
func connectDB(user, host string) (*pgxpool.Pool, error) {
	connStr := fmt.Sprintf("postgresql://%s@%s/libfinale", user, host)
	conn, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, err
	}

	err = conn.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	return conn, nil
}
