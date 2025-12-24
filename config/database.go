package config

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB(c *gin.Engine) {
	db := "root:@tcp(127.0.0.1:3306)/relasi_db?parseTime=true"

	database, err := gorm.Open(mysql.Open(db), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database!")
	}
	fmt.Println("Berhasil terhubung ke database!")

	DB = database
}
