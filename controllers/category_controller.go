package controllers

import (
	"net/http"
	"relasi/config"
	"relasi/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetCategory(c *gin.Context) {
	var categories []models.Category

	config.DB.Find(&categories)
	c.HTML(http.StatusOK, "category.html", gin.H{
		"categories": categories,
	})
}
func CreateCategoryPage(c *gin.Context) {
	c.HTML(http.StatusOK, "create_category.html", nil)
}
func CreateCategory(c *gin.Context) {
	var categorie models.Category

	categorie.Name = c.PostForm("name")

	config.DB.Create(&categorie)

	c.Redirect(http.StatusFound, "/category")
}
func UpdateCategoryPage(c *gin.Context) {
	var category models.Category

	id, _ := strconv.Atoi(c.Param("id"))
	config.DB.First(&category, id)

	c.HTML(http.StatusOK, "update_category.html", gin.H{
		"category": category,
	})
}
func UpdateCategory(c *gin.Context) {
	var category models.Category

	id, _ := strconv.Atoi(c.Param("id"))
	config.DB.First(&category, id)

	category.Name = c.PostForm("name")

	config.DB.Save(&category)

	c.Redirect(http.StatusFound, "/category")
}
func DeleteCategory(c *gin.Context) {
	var category models.Category

	id, _ := strconv.Atoi(c.Param("id"))
	config.DB.First(&category, id)

	config.DB.Delete(&category)

	c.Redirect(http.StatusFound, "/category")
}
