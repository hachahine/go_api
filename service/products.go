package service 

import (
	"github.com/hachahine/go_api/model"
	"gorm.io/gorm"
)


type ProductService struct{
	DB *gorm.DB
}

func NewProductService(db *gorm.DB) *ProductService{
	return &ProductService{DB: db}
}



// service handlers

func (ps *ProductService) ListProducts() ([]model.Product, error){
	var products []model.Product
	err := ps.DB.Find(&products).Error
	return products, err
}


func (ps *ProductService) GetProductById(id string) (model.Product, error){
	var products model.Product
	err := ps.DB.First(&products, id).Error
	return products, err
}


func (ps *ProductService) CreateProduct(product *model.Product) (*model.Product, error){
	err := ps.DB.Create(product).Error
	return product, err
}


func (ps *ProductService) UpdateProduct(product *model.Product) (*model.Product, error){
	err := ps.DB.Save(product).Error
	return product, err
}


func (ps *ProductService) DeleteProduct(id string) (model.Product, error){
	var products model.Product
	err := ps.DB.Delete(&products, id).Error
	return products, err 
}