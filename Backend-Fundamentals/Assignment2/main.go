package main

import (
	"fmt"
	"library-management/controllers"
	"library-management/models"
	"library-management/routes"
	"log"
	"net/http"
)

func main() {
	store := models.NewUserStore()

	userController := controllers.NewUserController(store)

	routes.SetupRoutes(userController)

	port := ":8080"
	fmt.Println("Server running on port", port)

	log.Fatal(http.ListenAndServe(port, nil))
}