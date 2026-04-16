package main

import (
	"log"

	"github.com/FelippeRibeiro/Korp_Teste_Felipe_Ribeiro/internal/database"
)

func main() {


	database, err := database.NewDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()
	
}
