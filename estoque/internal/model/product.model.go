package model

import (
	"context"
	"errors"
)

var (
	ErrProductNotFound     = errors.New("product not found")
	ErrInvalidProductCode  = errors.New("product code must be greater than zero")
	ErrInvalidProductSaldo = errors.New("product saldo must be zero or greater")
	ErrInvalidDescription  = errors.New("product description is required")
)

type Product struct {
	Codigo    int    `json:"codigo" db:"codigo"`
	Descricao string `json:"descricao" db:"descricao"`
	Saldo     int    `json:"saldo" db:"saldo"`
}

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *Product) error
	GetProductByID(ctx context.Context, id int) (*Product, error)
	GetAllProducts(ctx context.Context) ([]*Product, error)
	UpdateProduct(ctx context.Context, product *Product) error
	DeleteProduct(ctx context.Context, codigo int) error
}
