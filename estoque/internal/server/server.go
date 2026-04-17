package server

import (
	"fmt"
	"net/http"
	"os"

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

	server := http.NewServeMux()

	productRepository := repository.NewProductRepository(db)
	productUseCase := usecase.NewProductUseCase(productRepository)
	productController := controller.NewProductController(productUseCase)
	productController.SetupRoutes(server)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	fmt.Printf("Estoque service listening on port %s\n", port)
	if err := http.ListenAndServe(":"+port, server); err != nil {
		panic(err)
	}
}
