package server

import (
	"fmt"
	"net/http"
	"os"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/client"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/database"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/repository"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/server/controller"
	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/usecase"
)

func Server() {
	db, err := database.NewDB()
	if err != nil {
		panic(err)
	}
	defer db.Close()

	estoqueBaseURL := os.Getenv("ESTOQUE_BASE_URL")
	if estoqueBaseURL == "" {
		estoqueBaseURL = "http://localhost:8081"
	}

	estoqueClient, err := client.NewEstoqueAPIClient(estoqueBaseURL)
	if err != nil {
		panic(err)
	}

	server := http.NewServeMux()

	invoiceRepository := repository.NewInvoiceRepository(db)
	invoiceUseCase := usecase.NewInvoiceUseCase(invoiceRepository, estoqueClient)
	invoiceController := controller.NewInvoiceController(invoiceUseCase)
	invoiceController.SetupRoutes(server)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	fmt.Printf("Faturamento service listening on port %s\n", port)
	if err := http.ListenAndServe(":"+port, server); err != nil {
		panic(err)
	}
}
