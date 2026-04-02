package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/learning/gin-gorm-rest/config"
	"github.com/learning/gin-gorm-rest/models"
)

func UserController(c *gin.Context) {
	var users []models.User
	config.DB.Find(&users)
	c.JSON(200, users)
}

func CreateUser(c *gin.Context) {
	var user models.User
	c.BindJSON(&user)
	config.DB.Create(&user)
	c.JSON(200, user)
}

func UpdateUser(c *gin.Context) {
	var user models.User
	config.DB.Where("id = ?", c.Param("id")).First(&user)
	c.BindJSON(&user)
	config.DB.Save(&user)
	c.JSON(200, user)
}

func DeleteUser(c *gin.Context) {
	var user models.User
	config.DB.Delete(&user)
	c.JSON(200, user)
}

func GetUserById(c *gin.Context) {
	var user models.User
	config.DB.Find(&user)
	c.JSON(200, user)
}