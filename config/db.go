package config

import (
	"github.com/learning/gin-gorm-rest/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	db, err := gorm.Open(postgres.Open("postgres://postgres:zeshan@localhost:5433/cyberify?sslmode=disable"))
    if err != nil {
		panic(err)
	}
	db.AutoMigrate(&models.User{})
	DB = db
}