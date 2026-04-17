package usecase

import (
	"context"
	"fmt"
	"sort"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/client"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/model"
)

type estoqueClient interface {
	GetProductByID(ctx context.Context, id int) (*client.Product, error)
	UpdateProduct(ctx context.Context, codigo int, product client.Product) (*client.Product, error)
}

type InvoiceUseCase struct {
	invoiceRepository model.InvoiceRepository
	estoqueClient     estoqueClient
}

type PrintInvoiceOptions struct {
	SimulateFailure bool
}

type stockChange struct {
	produtoCodigo int
	descricao     string
	oldSaldo      int
	newSaldo      int
}

func NewInvoiceUseCase(invoiceRepository model.InvoiceRepository, estoqueClient estoqueClient) *InvoiceUseCase {
	return &InvoiceUseCase{
		invoiceRepository: invoiceRepository,
		estoqueClient:     estoqueClient,
	}
}

func (u *InvoiceUseCase) CreateInvoice(ctx context.Context, invoice *model.Invoice) (*model.Invoice, error) {
	if err := validateInvoiceItems(invoice.Itens); err != nil {
		return nil, err
	}

	normalizedItens := normalizeItems(invoice.Itens)
	for i, item := range normalizedItens {
		product, err := u.estoqueClient.GetProductByID(ctx, item.ProdutoCodigo)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", model.ErrEstoqueServiceFailure, err)
		}
		normalizedItens[i].ProdutoDescricaoSnapshot = product.Descricao
		normalizedItens[i].ValorTotal = normalizedItens[i].ValorUnitario * float64(normalizedItens[i].Quantidade)
	}

	invoice.Status = model.InvoiceStatusOpen
	invoice.Itens = normalizedItens
	return u.invoiceRepository.CreateInvoice(ctx, invoice)
}

func (u *InvoiceUseCase) GetInvoiceByID(ctx context.Context, id int64) (*model.Invoice, error) {
	if id <= 0 {
		return nil, model.ErrInvoiceNotFound
	}
	return u.invoiceRepository.GetInvoiceByID(ctx, id)
}

func (u *InvoiceUseCase) ListInvoices(ctx context.Context) ([]*model.Invoice, error) {
	return u.invoiceRepository.ListInvoices(ctx)
}

func (u *InvoiceUseCase) PrintInvoice(ctx context.Context, numero int64, options PrintInvoiceOptions) (*model.Invoice, error) {
	invoice, err := u.invoiceRepository.GetInvoiceByID(ctx, numero)
	if err != nil {
		return nil, err
	}

	if invoice.Status != model.InvoiceStatusOpen {
		return nil, model.ErrInvoiceCannotBePrinted
	}

	changes := make([]stockChange, 0, len(invoice.Itens))
	for _, item := range normalizeItems(invoice.Itens) {
		product, err := u.estoqueClient.GetProductByID(ctx, item.ProdutoCodigo)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", model.ErrEstoqueServiceFailure, err)
		}
		if product.Saldo < item.Quantidade {
			return nil, fmt.Errorf("%w: produto %d sem saldo suficiente", model.ErrInsufficientProductStock, item.ProdutoCodigo)
		}

		changes = append(changes, stockChange{
			produtoCodigo: item.ProdutoCodigo,
			descricao:     product.Descricao,
			oldSaldo:      product.Saldo,
			newSaldo:      product.Saldo - item.Quantidade,
		})
	}

	applied := make([]stockChange, 0, len(changes))
	for idx, change := range changes {
		if _, err := u.estoqueClient.UpdateProduct(ctx, change.produtoCodigo, client.Product{
			Codigo:    change.produtoCodigo,
			Descricao: change.descricao,
			Saldo:     change.newSaldo,
		}); err != nil {
			compensationErr := u.compensateStock(ctx, applied)
			if compensationErr != nil {
				return nil, fmt.Errorf("%w: %v; compensation failure: %v", model.ErrEstoqueServiceFailure, err, compensationErr)
			}
			return nil, fmt.Errorf("%w: %v; stock changes rolled back", model.ErrEstoqueServiceFailure, err)
		}

		applied = append(applied, change)

		if options.SimulateFailure && idx == 0 {
			compensationErr := u.compensateStock(ctx, applied)
			if compensationErr != nil {
				return nil, fmt.Errorf("%w: simulated failure triggered; compensation failure: %v", model.ErrEstoqueServiceFailure, compensationErr)
			}
			return nil, fmt.Errorf("%w: simulated failure triggered and recovered", model.ErrEstoqueServiceFailure)
		}
	}

	if err := u.invoiceRepository.MarkAsClosed(ctx, numero); err != nil {
		compensationErr := u.compensateStock(ctx, applied)
		if compensationErr != nil {
			return nil, fmt.Errorf("failed to close invoice: %v; compensation failure: %v", err, compensationErr)
		}
		return nil, fmt.Errorf("failed to close invoice: %w", err)
	}

	return u.invoiceRepository.GetInvoiceByID(ctx, numero)
}

func (u *InvoiceUseCase) compensateStock(ctx context.Context, applied []stockChange) error {
	for i := len(applied) - 1; i >= 0; i-- {
		change := applied[i]
		_, err := u.estoqueClient.UpdateProduct(ctx, change.produtoCodigo, client.Product{
			Codigo:    change.produtoCodigo,
			Descricao: change.descricao,
			Saldo:     change.oldSaldo,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func validateInvoiceItems(items []model.InvoiceItem) error {
	if len(items) == 0 {
		return model.ErrInvoiceMustHaveItems
	}

	for _, item := range items {
		if item.ProdutoCodigo <= 0 {
			return model.ErrInvalidProductCode
		}
		if item.Quantidade <= 0 {
			return model.ErrInvalidItemQuantity
		}
	}

	return nil
}

func normalizeItems(items []model.InvoiceItem) []model.InvoiceItem {
	merged := make(map[int]model.InvoiceItem)
	for _, item := range items {
		existing := merged[item.ProdutoCodigo]
		existing.ProdutoCodigo = item.ProdutoCodigo
		existing.Quantidade += item.Quantidade
		if existing.ValorUnitario == 0 {
			existing.ValorUnitario = item.ValorUnitario
		}
		merged[item.ProdutoCodigo] = existing
	}

	codes := make([]int, 0, len(merged))
	for code := range merged {
		codes = append(codes, code)
	}
	sort.Ints(codes)

	normalized := make([]model.InvoiceItem, 0, len(codes))
	for _, code := range codes {
		item := merged[code]
		normalized = append(normalized, model.InvoiceItem{
			ProdutoCodigo: code,
			Quantidade:    item.Quantidade,
			ValorUnitario: item.ValorUnitario,
		})
	}
	return normalized
}
