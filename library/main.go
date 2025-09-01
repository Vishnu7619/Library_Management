package main

import (
	"library/api/handlers"
	"library/config"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDb()

	r := gin.Default()

	r.POST("/auth", handlers.Authors)
	r.GET("/auth", handlers.Auth_Details)
	r.POST("/book", handlers.AddBook)
	r.GET("/book", handlers.BookDetails)
	r.GET("/authbook", handlers.AuthBooks)
	r.DELETE("/authbook/:id", handlers.DeleteBook)
	r.PUT("/authbook/:id", handlers.UpdateBook)

	r.Run(":8080")
}
