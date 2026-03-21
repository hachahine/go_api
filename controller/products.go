package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/hachahine/go_api/model"
	"github.com/hachahine/go_api/service"
)

type ProductController struct{
	Service *service.ProductService
}

func NewProductController(service *service.ProductService) *ProductController{
	return &ProductController{Service: service}
}

func (pc *ProductController) RegisterRoutes(r *gin.Engine){
	routes := r.Group("/products")
	routes.GET("", pc.ListProducts)
	routes.GET("/:id", pc.GetProductById)
	routes.DELETE("/:id", pc.DeleteProduct)
	routes.POST("", pc.CreateProduct)
	routes.PUT("", pc.UpdateProduct)
}




// controller handlers

func (pc *ProductController) ListProducts(c *gin.Context){
	products, err := pc.Service.ListProducts()
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}

func (pc *ProductController) GetProductById(c *gin.Context){
	id := c.Param("id")

	product, err := pc.Service.GetProductById(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}


func (pc *ProductController) CreateProduct(c *gin.Context){
	var product model.Product
	err := c.ShouldBindJSON(&product)

	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	createdProduct, err := pc.Service.CreateProduct(&product)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, createdProduct)
}


func (pc *ProductController) UpdateProduct(c *gin.Context){
	var product model.Product
	err := c.ShouldBindJSON(&product)

	if err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedProduct, err := pc.Service.UpdateProduct(&product)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedProduct)
}


func (pc *ProductController) DeleteProduct(c *gin.Context){
	id := c.Param("id")

	product, err := pc.Service.DeleteProduct(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, product)
}