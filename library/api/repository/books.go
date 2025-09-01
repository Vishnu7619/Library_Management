package repository

import (
	"library/api/models"
	"library/config"
)

func BookAdd(book models.Books) error {
	query := `INSERT INTO book(title,author_code,price,stock) VALUES($1,$2,$3,$4)`
	_, err := config.DB.Exec(query, book.Title, book.Author_Code, book.Price, book.Stock)
	return err
}

func GetAllBook() ([]models.Books, error) {
	query := `SELECT id, title, author_code, price, stock FROM book`
	row, err := config.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer row.Close()
	var book []models.Books
	for row.Next() {
		var b models.Books
		err = row.Scan(&b.Id, &b.Title, &b.Author_Code, &b.Price, &b.Stock)
		if err != nil {
			return nil, err
		} else {
			book = append(book, b)
		}
	}
	return book, nil

}
func GetAuthBook(code models.Code) ([]models.Books, error) {
	query := `SELECT id, title, author_code, price, stock FROM book WHERE author_code = $1`
	row, err := config.DB.Query(query, code.Auth_Code)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	var book []models.Books
	for row.Next() {
		var b models.Books
		err = row.Scan(&b.Id, &b.Title, &b.Author_Code, &b.Price, &b.Stock)
		if err != nil {
			return nil, err
		} else {
			book = append(book, b)
		}

	}
	return book, nil
}
func DeleteAuthBook(id int) error {
	query := `DELETE FROM book WHERE id = $1`
	_, err := config.DB.Exec(query, id)
	return err
}

func UpdateAuthBook(book models.Books, id int) error {
	query := `UPDATE book SET title=$1, author_code=$2, price=$3, stock=$4 WHERE id = $5`
	_, err := config.DB.Exec(query, book.Title, book.Author_Code, book.Price, book.Stock, id)
	return err
}
