package usecase

import (
	"context"
	"strings"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/model"
)

type ProductUseCase struct {
	productRepository model.ProductRepository
}

func NewProductUseCase(productRepository model.ProductRepository) *ProductUseCase {
	return &ProductUseCase{
		productRepository: productRepository,
	}
}

func (u *ProductUseCase) CreateProduct(ctx context.Context, product *model.Product) error {
	if err := validateProduct(product); err != nil {
		return err
	}

	return u.productRepository.CreateProduct(ctx, product)
}

func (u *ProductUseCase) GetProductByID(ctx context.Context, id int) (*model.Product, error) {
	if id <= 0 {
		return nil, model.ErrInvalidProductCode
	}

	return u.productRepository.GetProductByID(ctx, id)
}

func (u *ProductUseCase) GetAllProducts(ctx context.Context) ([]*model.Product, error) {
	return u.productRepository.GetAllProducts(ctx)
}

func (u *ProductUseCase) UpdateProduct(ctx context.Context, product *model.Product) error {
	if err := validateProduct(product); err != nil {
		return err
	}

	return u.productRepository.UpdateProduct(ctx, product)
}

func (u *ProductUseCase) DeleteProduct(ctx context.Context, codigo int) error {
	if codigo <= 0 {
		return model.ErrInvalidProductCode
	}

	return u.productRepository.DeleteProduct(ctx, codigo)
}

func validateProduct(product *model.Product) error {
	if product.Codigo <= 0 {
		return model.ErrInvalidProductCode
	}

	if product.Saldo < 0 {
		return model.ErrInvalidProductSaldo
	}

	if strings.TrimSpace(product.Descricao) == "" {
		return model.ErrInvalidDescription
	}

	return nil
}
