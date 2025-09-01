package models

type Authors struct {
	Id           int    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name         string `json:"name" binding:"required"`
	Bio          string `json:"bio"`
	Authors_code string `json:"authors_code"`
}
type Books struct {
	Id          int     `json:"id"`
	Title       string  `json:"title" binding:"required"`
	Author_Code string  `json:"author_code" binding:"required"`
	Price       float32 `json:"price" binding:"required"`
	Stock       int     `json:"stock"`
}
type Code struct {
	Auth_Code string `json:"author_code" binding:"required"`
}
