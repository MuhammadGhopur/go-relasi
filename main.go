package main

import (
	"relasi/config"
	"relasi/models"
	"relasi/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.LoadHTMLGlob("views/**/*")

	config.ConnectDB(r)

	config.DB.AutoMigrate(&models.Category{}, models.Product{})

	routes.Routes(r)

	r.Run(":3000")
}
