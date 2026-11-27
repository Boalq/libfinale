package models

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type Book struct {
	Title       string
	Description string
	Author      string
	PublishYear int
}

type BookModel struct {
	Book   Book
	DBconn *pgx.Conn
}

func (b *BookModel) Insert(title string, desc string, author string, year int) {
	stmt := `INSERT INTO book (title, description, author, year) 
	VALUES ($1, $2, $3, $4);`

	b.DBconn.Exec(context.Background(), stmt, title, desc, author, year)
}

func (b *BookModel) Query(title string) error {
	stmt := `SELECT * FROM book
	WHERE title = $1;`

	book := Book{}

	row := b.DBconn.QueryRow(context.Background(), stmt, title)
	err := row.Scan(&book.Title, &book.Description, &book.Author, &book.PublishYear)
	if err != nil {
		return err
	}

	b.Book = book
	return nil
}
