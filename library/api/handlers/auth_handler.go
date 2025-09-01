package handlers

import (
	"fmt"
	"library/api/models"
	"library/api/repository"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Authors(c *gin.Context) {
	var auth models.Authors
	if err := c.ShouldBindJSON(&auth); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"err": "All fields are required"})
		return
	}

	if err := repository.AuthInsert(auth); err != nil {
		fmt.Println("Insert failed:", err)
	} else {
		fmt.Println("Insert Success")
	}
	c.JSON(http.StatusAccepted, gin.H{"Added": auth.Name + " added succesfully"})

}

func Auth_Details(c *gin.Context) {
	authors, err := repository.AuthSelect()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch authors: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"authors": authors})
}
