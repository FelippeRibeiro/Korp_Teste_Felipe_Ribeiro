package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/model"
	"github.com/jmoiron/sqlx"
)

type ProductRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) *ProductRepository {
	return &ProductRepository{
		db: db,
	}
}

func (r *ProductRepository) CreateProduct(ctx context.Context, product *model.Product) error {
	query := `INSERT INTO produtos (codigo, descricao, saldo) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, query, product.Codigo, product.Descricao, product.Saldo)
	if err != nil {
		return err
	}
	return nil
}

func (r *ProductRepository) GetProductByID(ctx context.Context, id int) (*model.Product, error) {
	query := `SELECT codigo, descricao, saldo FROM produtos WHERE codigo = $1`
	product := &model.Product{}
	err := r.db.GetContext(ctx, product, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrProductNotFound
		}
		return nil, err
	}
	return product, nil
}

func (r *ProductRepository) UpdateProduct(ctx context.Context, product *model.Product) error {
	query := `UPDATE produtos SET descricao = $1, saldo = $2 WHERE codigo = $3`
	result, err := r.db.ExecContext(ctx, query, product.Descricao, product.Saldo, product.Codigo)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return model.ErrProductNotFound
	}
	return nil
}

func (r *ProductRepository) DeleteProduct(ctx context.Context, codigo int) error {
	query := `DELETE FROM produtos WHERE codigo = $1`
	result, err := r.db.ExecContext(ctx, query, codigo)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return model.ErrProductNotFound
	}
	return nil
}

func (r *ProductRepository) GetAllProducts(ctx context.Context) ([]*model.Product, error) {
	query := `SELECT codigo, descricao, saldo FROM produtos ORDER BY codigo ASC`
	products := []*model.Product{}
	err := r.db.SelectContext(ctx, &products, query)
	if err != nil {
		return nil, err
	}
	return products, nil
}
