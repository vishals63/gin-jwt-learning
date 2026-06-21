package controller

import (
	"jwt-learning/dtos"
	"jwt-learning/models"
	"jwt-learning/repository"
	"jwt-learning/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {

	var req dtos.Registerdtos

	err := c.ShouldBindJSON(&req)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	password, err := utils.HashPassword(req.Password)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "errorin hashing the password",
			"data":    err.Error(),
		})
	}

	err = repository.CreateUser(req.Username, password)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User Registered Successfully",
	})
}

func Login(c *gin.Context) {

	var req dtos.Logindto

	err := c.ShouldBindJSON(&req)

	if err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	var user *models.User

	user, err = repository.FetchUserDetails(req.Username)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"message": err.Error(),
		})
	}

	err = utils.CheckPassword(req.Password, user.Password)

	if err != nil {

		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Incorrect password",
		})
		return
	}

	token, err := utils.GenerateToken(
		user.Username,
	)

	if err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to generate token",
		})

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login Successful",
		"token":   token,
	})

}
