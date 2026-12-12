package models

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Book struct {
	Title       string `json:"title"`
	Description string `json:"desc"`
	Author      string `json:"author"`
	PublishYear int    `json:"pubyear"`
}

// Model for SQL actions
type BookModel struct {
	Book   Book
	DBconn *pgxpool.Pool
}

// Insert Book in to PostgreSQL DB
func (b *BookModel) Insert(bk Book) error {
	stmt := `INSERT INTO book (title, description, author, year) 
	VALUES ($1, $2, $3, $4);`

	_, err := b.DBconn.Exec(context.Background(), stmt, bk.Title, bk.Description, bk.Author, bk.PublishYear)
	if err != nil {
		return err
	}
	return nil
}

// Query a Book PostgreSQL DB entry
func (b *BookModel) Get(title string) (Book, error) {
	stmt := `SELECT * FROM book
	WHERE title = $1;`

	bk := Book{}

	row := b.DBconn.QueryRow(context.Background(), stmt, title)
	err := row.Scan(&bk.Title, &bk.Description, &bk.Author, &bk.PublishYear)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return Book{}, ErrEntryFound
		default:
			return Book{}, err
		}
	}

	return bk, nil
}

// Query the whole rows of Books
func (b *BookModel) QueryAll() ([]Book, error) {
	stmt := `SELECT * FROM book;`

	var bks []Book

	rows, err := b.DBconn.Query(context.Background(), stmt)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		bk := Book{}

		err = rows.Scan(&bk.Title, &bk.Description, &bk.Author, &bk.PublishYear)
		if err != nil {
			return nil, err
		}

		bks = append(bks, bk)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return bks, nil
}

// DELETE all entries that matches the title
func (b *BookModel) Delete(title string) error {
	stmt := `DELETE FROM book
        WHERE title = $1;`

	_, err := b.DBconn.Exec(context.Background(), stmt, title)
	if err != nil {
		return err
	}

	return nil
}
