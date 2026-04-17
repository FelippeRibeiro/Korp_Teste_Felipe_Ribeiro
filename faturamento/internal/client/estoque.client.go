package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Product struct {
	Codigo    int    `json:"codigo"`
	Descricao string `json:"descricao"`
	Saldo     int    `json:"saldo"`
}

type estoqueErrorResponse struct {
	Error string `json:"error"`
}

type EstoqueAPIClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewEstoqueAPIClient(baseURL string) (*EstoqueAPIClient, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("estoque baseURL is required")
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid estoque baseURL: %w", err)
	}

	if parsedURL.Scheme == "" || parsedURL.Host == "" {
		return nil, errors.New("estoque baseURL must include scheme and host")
	}

	return &EstoqueAPIClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}, nil
}

func (c *EstoqueAPIClient) CheckHealth(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return c.parseServiceError(resp)
	}

	return nil
}

func (c *EstoqueAPIClient) CreateProduct(ctx context.Context, product Product) (*Product, error) {
	resp, err := c.doJSONRequest(ctx, http.MethodPost, c.baseURL+"/products", product)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, c.parseServiceError(resp)
	}

	var created Product
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		return nil, fmt.Errorf("failed to decode create product response: %w", err)
	}

	return &created, nil
}

func (c *EstoqueAPIClient) ListProducts(ctx context.Context) ([]Product, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/products", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseServiceError(resp)
	}

	var products []Product
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, fmt.Errorf("failed to decode list products response: %w", err)
	}

	return products, nil
}

func (c *EstoqueAPIClient) GetProductByID(ctx context.Context, id int) (*Product, error) {
	codigo := id
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/products/%d", c.baseURL, codigo), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseServiceError(resp)
	}

	var product Product
	if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
		return nil, fmt.Errorf("failed to decode get product response: %w", err)
	}

	return &product, nil
}

func (c *EstoqueAPIClient) UpdateProduct(ctx context.Context, codigo int, product Product) (*Product, error) {
	product.Codigo = codigo

	resp, err := c.doJSONRequest(ctx, http.MethodPut, fmt.Sprintf("%s/products/%d", c.baseURL, codigo), product)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, c.parseServiceError(resp)
	}

	var updated Product
	if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
		return nil, fmt.Errorf("failed to decode update product response: %w", err)
	}

	return &updated, nil
}

func (c *EstoqueAPIClient) DeleteProduct(ctx context.Context, codigo int) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, fmt.Sprintf("%s/products/%d", c.baseURL, codigo), nil)
	if err != nil {
		return err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		return c.parseServiceError(resp)
	}

	return nil
}

func (c *EstoqueAPIClient) doJSONRequest(ctx context.Context, method string, endpoint string, payload any) (*http.Response, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	return c.httpClient.Do(req)
}

func (c *EstoqueAPIClient) parseServiceError(resp *http.Response) error {
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("estoque service returned status %d", resp.StatusCode)
	}

	var serviceErr estoqueErrorResponse
	if err := json.Unmarshal(respBody, &serviceErr); err == nil && strings.TrimSpace(serviceErr.Error) != "" {
		return fmt.Errorf("estoque service error (%d): %s", resp.StatusCode, serviceErr.Error)
	}

	return fmt.Errorf("estoque service error (%d): %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
}

func (c *EstoqueAPIClient) BuildProductCodePath(codigo int) string {
	return c.baseURL + "/products/" + strconv.Itoa(codigo)
}
