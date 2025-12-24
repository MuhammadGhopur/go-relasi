package controllers

import (
	"net/http"
	"relasi/config"
	"relasi/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetProduct(c *gin.Context) {
	var products []models.Product

	config.DB.Preload("Category").Find(&products)
	c.HTML(http.StatusOK, "product.html", gin.H{
		"products": products,
	})
}

func CreateProductPage(c *gin.Context) {
	var categories []models.Category
	config.DB.Find(&categories)

	c.HTML(http.StatusOK, "create_product.html", gin.H{
		"categories": categories,
	})
}
func CreateProduct(c *gin.Context) {
	name := c.PostForm("name")
	price := c.PostForm("price")
	categoryID := c.PostForm("category_id")

	priceInt, _ := strconv.Atoi(price)
	categoryUint, _ := strconv.ParseUint(categoryID, 10, 32)

	product := models.Product{
		Name:       name,
		Price:      priceInt,
		CategoryID: uint(categoryUint),
	}

	config.DB.Create(&product)

	c.Redirect(http.StatusSeeOther, "/product")
}
func UpdateProductPage(c *gin.Context) {
	var product models.Product
	var categories []models.Category

	id, _ := strconv.Atoi(c.Param("id"))
    config.DB.First(&product, id)
    config.DB.Find(&categories)

	c.HTML(http.StatusFound, "update_product.html", gin.H{
    	"product":    product,
    	"categories": categories,
    })
}
func UpdateProduct(c *gin.Context) {
	var product models.Product

	id, _ := strconv.Atoi(c.Param("id"))
	config.DB.First(&product, id)

	name := c.PostForm("name")
	price := c.PostForm("price")
	categoryID := c.PostForm("category_id")

	config.DB.First(&product, id)

	priceInt, _ := strconv.Atoi(price)
	categoryUint, _ := strconv.ParseUint(categoryID, 10, 32)

	product.Name = name
	product.Price = priceInt
	product.CategoryID = uint(categoryUint)

	config.DB.Save(&product)

	c.Redirect(http.StatusFound, "/product")

}
func DeleteProduct(c *gin.Context) {
	var product models.Product

	id, _ := strconv.Atoi(c.Param("id"))
	config.DB.First(&product, id)

	config.DB.Delete(&product)
	c.Redirect(http.StatusFound, "/product")
}
