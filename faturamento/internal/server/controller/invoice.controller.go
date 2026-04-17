package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/model"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/usecase"
)

type InvoiceController struct {
	invoiceUseCase *usecase.InvoiceUseCase
}

type createInvoiceRequest struct {
	Itens []model.InvoiceItem `json:"itens"`
}

type printInvoiceRequest struct {
	SimulateFailure bool `json:"simulate_failure"`
}

func NewInvoiceController(invoiceUseCase *usecase.InvoiceUseCase) *InvoiceController {
	return &InvoiceController{
		invoiceUseCase: invoiceUseCase,
	}
}

func (c *InvoiceController) SetupRoutes(server *http.ServeMux) {
	server.HandleFunc("GET /health", c.healthCheck)
	server.HandleFunc("POST /invoices", c.createInvoice)
	server.HandleFunc("GET /invoices", c.listInvoices)
	server.HandleFunc("GET /invoices/{numero}", c.getInvoiceByNumero)
	server.HandleFunc("POST /invoices/{numero}/print", c.printInvoice)
}

func (c *InvoiceController) healthCheck(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (c *InvoiceController) createInvoice(w http.ResponseWriter, r *http.Request) {
	var request createInvoiceRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	created, err := c.invoiceUseCase.CreateInvoice(r.Context(), &model.Invoice{
		Itens: request.Itens,
	})
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (c *InvoiceController) listInvoices(w http.ResponseWriter, r *http.Request) {
	invoices, err := c.invoiceUseCase.ListInvoices(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list invoices")
		return
	}

	writeJSON(w, http.StatusOK, invoices)
}

func (c *InvoiceController) getInvoiceByNumero(w http.ResponseWriter, r *http.Request) {
	numero, ok := parseInvoiceNumero(w, r)
	if !ok {
		return
	}

	invoice, err := c.invoiceUseCase.GetInvoiceByID(r.Context(), numero)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, invoice)
}

func (c *InvoiceController) printInvoice(w http.ResponseWriter, r *http.Request) {
	numero, ok := parseInvoiceNumero(w, r)
	if !ok {
		return
	}

	options := usecase.PrintInvoiceOptions{}
	if r.ContentLength > 0 {
		var request printInvoiceRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		options.SimulateFailure = request.SimulateFailure
	}

	invoice, err := c.invoiceUseCase.PrintInvoice(r.Context(), numero, options)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, invoice)
}

func parseInvoiceNumero(w http.ResponseWriter, r *http.Request) (int64, bool) {
	numero, err := strconv.ParseInt(r.PathValue("numero"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid invoice number")
		return 0, false
	}
	return numero, true
}

func writeUseCaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrInvoiceMustHaveItems),
		errors.Is(err, model.ErrInvalidProductCode),
		errors.Is(err, model.ErrInvalidItemQuantity),
		errors.Is(err, model.ErrInvoiceCannotBePrinted):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, model.ErrInsufficientProductStock):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, model.ErrInvoiceNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, model.ErrEstoqueServiceFailure):
		writeError(w, http.StatusBadGateway, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
