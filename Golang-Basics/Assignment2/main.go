package main

import (
	"expense-tracker/routes"
	"fmt"
	"log"
	"net/http"
)

func main() {
	router := routes.SetupRoutes()
	port := ":8080"

	fmt.Println("Server is running on http://localhost", port)
	log.Fatal(http.ListenAndServe(port, router))
}
