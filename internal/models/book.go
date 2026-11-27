package models

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Book struct {
	Title       string
	Description string
	Author      string
	PublishYear int
}

// Model for SQL actions
type BookModel struct {
	Book   Book
	DBconn *pgx.Conn
}

// Insert Book in to PostgreSQL DB
func (b *BookModel) Insert(title string, desc string, author string, year int) error {
	stmt := `INSERT INTO book (title, description, author, year) 
	VALUES ($1, $2, $3, $4);`

	_, err := b.DBconn.Exec(context.Background(), stmt, title, desc, author, year)
	if err != nil {
		return err
	}
	return nil
}

// Query a Book PostgreSQL DB entry
func (b *BookModel) Query(title string) error {
	stmt := `SELECT * FROM book
	WHERE title = $1;`

	book := Book{}

	row := b.DBconn.QueryRow(context.Background(), stmt, title)
	err := row.Scan(&book.Title, &book.Description, &book.Author, &book.PublishYear)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return NoEntryFound
		default:
			return err
		}
	}

	b.Book = book
	return nil
}
