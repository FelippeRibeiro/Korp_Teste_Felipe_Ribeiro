package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/model"
	"github.com/jmoiron/sqlx"
)

type InvoiceRepository struct {
	db *sqlx.DB
}

func NewInvoiceRepository(db *sqlx.DB) *InvoiceRepository {
	return &InvoiceRepository{
		db: db,
	}
}

func (r *InvoiceRepository) CreateInvoice(ctx context.Context, invoice *model.Invoice) (*model.Invoice, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var numero int64
	err = tx.QueryRowxContext(ctx, `INSERT INTO notas_fiscais (status) VALUES ($1) RETURNING codigo`, model.InvoiceStatusOpen).Scan(&numero)
	if err != nil {
		return nil, err
	}

	for _, item := range invoice.Itens {
		_, err := tx.ExecContext(
			ctx,
			`INSERT INTO itens_notas_fiscais (nota_fiscal_codigo, produto_codigo, nome, quantidade, valor_unitario, valor_total) VALUES ($1, $2, $3, $4, $5, $6)`,
			numero,
			item.ProdutoCodigo,
			item.ProdutoDescricaoSnapshot,
			item.Quantidade,
			item.ValorUnitario,
			item.ValorTotal,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetInvoiceByID(ctx, numero)
}

func (r *InvoiceRepository) GetInvoiceByID(ctx context.Context, id int64) (*model.Invoice, error) {
	invoice := &model.Invoice{}
	err := r.db.GetContext(
		ctx,
		invoice,
		`SELECT codigo, status, data_emissao FROM notas_fiscais WHERE codigo = $1`,
		id,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrInvoiceNotFound
		}
		return nil, err
	}

	items := make([]model.InvoiceItem, 0)
	err = r.db.SelectContext(
		ctx,
		&items,
		`SELECT codigo, nota_fiscal_codigo, produto_codigo, nome, quantidade, valor_unitario, valor_total FROM itens_notas_fiscais WHERE nota_fiscal_codigo = $1 ORDER BY codigo ASC`,
		id,
	)
	if err != nil {
		return nil, err
	}

	invoice.Itens = items
	return invoice, nil
}

func (r *InvoiceRepository) ListInvoices(ctx context.Context) ([]*model.Invoice, error) {
	invoices := make([]*model.Invoice, 0)
	err := r.db.SelectContext(ctx, &invoices, `SELECT codigo, status, data_emissao FROM notas_fiscais ORDER BY codigo ASC`)
	if err != nil {
		return nil, err
	}

	for _, invoice := range invoices {
		items := make([]model.InvoiceItem, 0)
		err := r.db.SelectContext(
			ctx,
			&items,
			`SELECT codigo, nota_fiscal_codigo, produto_codigo, nome, quantidade, valor_unitario, valor_total FROM itens_notas_fiscais WHERE nota_fiscal_codigo = $1 ORDER BY codigo ASC`,
			invoice.ID,
		)
		if err != nil {
			return nil, err
		}
		invoice.Itens = items
	}

	return invoices, nil
}

func (r *InvoiceRepository) MarkAsClosed(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE notas_fiscais SET status = $1 WHERE codigo = $2 AND status = $3`,
		model.InvoiceStatusClosed,
		id,
		model.InvoiceStatusOpen,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		invoice, err := r.GetInvoiceByID(ctx, id)
		if err != nil {
			return err
		}
		if invoice.Status != model.InvoiceStatusOpen {
			return model.ErrInvoiceCannotBePrinted
		}
	}

	return nil
}
