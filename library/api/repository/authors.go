package repository

import (
	"library/config"
	//"library/api/handlers"
	"library/api/models"
)

func AuthInsert(auth models.Authors) error {
	query := `INSERT INTO author (name,bio) values($1,$2)`
	_, err := config.DB.Exec(query, auth.Name, auth.Bio)
	return err
}

func AuthSelect() ([]models.Authors, error) {
	query := `SELECT * FROM author `
	row, err := config.DB.Query(query)

	if err != nil {
		return nil, err
	}
	defer row.Close()
	var author []models.Authors
	for row.Next() {
		var a models.Authors
		if err := row.Scan(&a.Id, &a.Name, &a.Bio, &a.Authors_code); err != nil {
			return nil, err
		} else {
			author = append(author, a)
		}
	}
	return author, nil
}
