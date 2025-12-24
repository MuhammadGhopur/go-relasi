package routes

import (
	"relasi/controllers"

	"github.com/gin-gonic/gin"
)

func Routes(r *gin.Engine) {
	r.GET("/category", controllers.GetCategory)
	r.GET("/category/create", controllers.CreateCategoryPage)
	r.POST("/category", controllers.CreateCategory)
	r.GET("/category/update/:id", controllers.UpdateCategoryPage)
	r.POST("/category/update/:id", controllers.UpdateCategory)
	r.GET("/category/delete/:id", controllers.DeleteCategory)

	r.GET("/product", controllers.GetProduct)
	r.GET("/product/create", controllers.CreateProductPage)
	r.POST("/product/create", controllers.CreateProduct)
	r.GET("/product/update/:id", controllers.UpdateProductPage)
	r.POST("/product/update/:id", controllers.UpdateProduct)
	r.GET("/product/delete/:id", controllers.DeleteProduct)

}
