package main

import (
	"log"

	"project-app-inventaris-cli-aditff/cmd"
	db "project-app-inventaris-cli-aditff/database"
	"project-app-inventaris-cli-aditff/handler"
	"project-app-inventaris-cli-aditff/repository"
	"project-app-inventaris-cli-aditff/service"
)

func main() {
	// Initialize PostgreSQL database connection
	conn, err := db.ConnectDB()
	if err != nil {
		log.Fatalf("Database error: %v", err)
	}

	// Dependency injection for category modul
	categoryRepo := repository.NewCategoryRepository(conn)
	categoryService := service.NewCategoryService(categoryRepo)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	// Dependency injection for item ategori modul
	itemRepo := repository.NewItemRepository(conn)
	itemService := service.NewItemService(itemRepo)
	itemHandler := handler.NewItemHandler(itemService)

	// Register Handler
	cmd.RegisterHandlers(categoryHandler, itemHandler)

	// Execute CLI
	if err := cmd.Execute(); err != nil {
		log.Fatalf("Command execution error: %v", err)
	}
}
