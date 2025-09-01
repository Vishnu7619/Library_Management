package handlers

import (
	"library/api/models"
	"library/api/repository"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func AddBook(c *gin.Context) {
	var book models.Books
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "All fields are required"})
		return
	}
	if err := repository.BookAdd(book); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add book"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Book Added Successfully"})
}

func BookDetails(c *gin.Context) {
	book, err := repository.GetAllBook()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch books"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"books": book})
}
func AuthBooks(c *gin.Context) {
	var code models.Code
	if err := c.ShouldBindBodyWithJSON(&code); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "All fields are required"})
		return
	}
	auth_book, err := repository.GetAuthBook(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "No books found for this author"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"books": auth_book})
}

func DeleteBook(c *gin.Context) {
	id := c.Param("id")
	bookID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	err = repository.DeleteAuthBook(bookID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Book successfully deleted"})
}

func UpdateBook(c *gin.Context) {
	id := c.Param("id")
	bookID, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid book ID"})
		return
	}

	var book models.Books
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "All fields are required"})
		return
	}

	err = repository.UpdateAuthBook(book, bookID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Book successfully updated"})
}
