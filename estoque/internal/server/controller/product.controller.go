package controller

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/model"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/usecase"
)

type ProductController struct {
	productUseCase *usecase.ProductUseCase
}

func NewProductController(productUseCase *usecase.ProductUseCase) *ProductController {
	return &ProductController{
		productUseCase: productUseCase,
	}
}

func (c *ProductController) SetupRoutes(server *http.ServeMux) {
	server.HandleFunc("GET /health", c.healthCheck)
	server.HandleFunc("POST /products", c.createProduct)
	server.HandleFunc("GET /products", c.listProducts)
	server.HandleFunc("GET /products/{codigo}", c.getProductByCodigo)
	server.HandleFunc("PUT /products/{codigo}", c.updateProduct)
	server.HandleFunc("DELETE /products/{codigo}", c.deleteProduct)
}

func (c *ProductController) healthCheck(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (c *ProductController) createProduct(w http.ResponseWriter, r *http.Request) {
	var product model.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := c.productUseCase.CreateProduct(r.Context(), &product); err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, product)
}

func (c *ProductController) listProducts(w http.ResponseWriter, r *http.Request) {
	products, err := c.productUseCase.GetAllProducts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	writeJSON(w, http.StatusOK, products)
}

func (c *ProductController) getProductByCodigo(w http.ResponseWriter, r *http.Request) {
	codigo, ok := parseCodigo(w, r)
	if !ok {
		return
	}

	product, err := c.productUseCase.GetProductByID(r.Context(), codigo)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (c *ProductController) updateProduct(w http.ResponseWriter, r *http.Request) {
	codigo, ok := parseCodigo(w, r)
	if !ok {
		return
	}

	var product model.Product
	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	product.Codigo = codigo

	if err := c.productUseCase.UpdateProduct(r.Context(), &product); err != nil {
		writeUseCaseError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

func (c *ProductController) deleteProduct(w http.ResponseWriter, r *http.Request) {
	codigo, ok := parseCodigo(w, r)
	if !ok {
		return
	}

	if err := c.productUseCase.DeleteProduct(r.Context(), codigo); err != nil {
		writeUseCaseError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseCodigo(w http.ResponseWriter, r *http.Request) (int, bool) {
	codigo, err := strconv.Atoi(r.PathValue("codigo"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid product code")
		return 0, false
	}
	return codigo, true
}

func writeUseCaseError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, model.ErrInvalidProductCode),
		errors.Is(err, model.ErrInvalidProductSaldo),
		errors.Is(err, model.ErrInvalidDescription):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, model.ErrProductNotFound):
		writeError(w, http.StatusNotFound, err.Error())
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
