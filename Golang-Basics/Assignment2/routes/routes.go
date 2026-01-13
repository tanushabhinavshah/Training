package routes

import (
	"expense-tracker/controllers"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	router := mux.NewRouter()

	// POST /expenses
	router.HandleFunc("/expenses", controllers.AddExpense).Methods("POST")

	// GET /expenses
	router.HandleFunc("/expenses", controllers.GetAllExpenses).Methods("GET")

	// GET /total
	router.HandleFunc("/expenses/total", controllers.CalculateTotal).Methods("GET")

	// GET /expenses/category
	router.HandleFunc("/expenses/{category}", controllers.GetExpensesByCategory).Methods("GET")

	return router
}
