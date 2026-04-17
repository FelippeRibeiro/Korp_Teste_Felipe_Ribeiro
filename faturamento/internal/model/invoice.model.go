package model

import (
	"context"
	"errors"
	"time"
)

const (
	InvoiceStatusOpen   = "ABERTA"
	InvoiceStatusClosed = "FECHADA"
)

var (
	ErrInvoiceNotFound          = errors.New("invoice not found")
	ErrInvoiceMustHaveItems     = errors.New("invoice must have at least one item")
	ErrInvalidProductCode       = errors.New("item product code must be greater than zero")
	ErrInvalidItemQuantity      = errors.New("item quantity must be greater than zero")
	ErrInvoiceCannotBePrinted   = errors.New("only open invoices can be printed")
	ErrInsufficientProductStock = errors.New("insufficient product stock")
	ErrEstoqueServiceFailure    = errors.New("failed to process stock in estoque service")
)

type Invoice struct {
	ID          int64         `json:"numero" db:"codigo"`
	Status      string        `json:"status" db:"status"`
	Itens       []InvoiceItem `json:"itens"`
	DataEmissao time.Time     `json:"data_emissao,omitempty" db:"data_emissao"`
}

type InvoiceItem struct {
	ID                       int64   `json:"id,omitempty" db:"codigo"`
	InvoiceID                int64   `json:"nota_numero,omitempty" db:"nota_fiscal_codigo"`
	ProdutoCodigo            int     `json:"produto_codigo" db:"produto_codigo"`
	ProdutoDescricaoSnapshot string  `json:"produto_descricao_snapshot,omitempty" db:"nome"`
	Quantidade               int     `json:"quantidade" db:"quantidade"`
	ValorUnitario            float64 `json:"valor_unitario" db:"valor_unitario"`
	ValorTotal               float64 `json:"valor_total" db:"valor_total"`
}

type InvoiceRepository interface {
	CreateInvoice(ctx context.Context, invoice *Invoice) (*Invoice, error)
	GetInvoiceByID(ctx context.Context, id int64) (*Invoice, error)
	ListInvoices(ctx context.Context) ([]*Invoice, error)
	MarkAsClosed(ctx context.Context, id int64) error
}
