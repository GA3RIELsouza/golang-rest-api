package usecase

import (
	"api/internal/model"
	"api/internal/repository"
)

type ProductUsecase struct {
	repository *repository.ProductRepository
}

func NewProductUsecase(repository *repository.ProductRepository) *ProductUsecase {
	return &ProductUsecase{
		repository: repository,
	}
}

func (pu *ProductUsecase) CreateProduct(product *model.Product) error {
	return pu.repository.CreateProduct(product)
}

func (pu *ProductUsecase) GetProducts() ([]model.Product, error) {
	return pu.repository.GetProducts()
}

func (pu *ProductUsecase) GetProductById(id int) (*model.Product, error) {
	return pu.repository.GetProductById(id)
}

func (pu *ProductUsecase) UpdateProduct(id int, product *model.Product) error {
	return pu.repository.UpdateProduct(id, product)
}

func (pu *ProductUsecase) DeleteProduct(id int) (*model.Product, error) {
	return pu.repository.DeleteProduct(id)
}
