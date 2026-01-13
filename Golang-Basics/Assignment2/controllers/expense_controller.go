package controllers

import (
	"encoding/json"
	"expense-tracker/database"
	"expense-tracker/models"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func AddExpense(w http.ResponseWriter, r *http.Request) {
	var expense models.Expense

	err := json.NewDecoder(r.Body).Decode(&expense)
	if err != nil {
		http.Error(w, "Invalid Input!", http.StatusBadRequest)
		return
	}

	if expense.Date.IsZero() {
		expense.Date = time.Now()
	}

	newExpense := database.AddExpense(expense)

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newExpense)

}

func GetAllExpenses(w http.ResponseWriter, r *http.Request) {
	// var allExpenses []models.Expense
	// allExpenses = database.GetAllExpenses() // short declaration is better
	allExpenses := database.GetAllExpenses()

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{ // a bit more detailed output
		"success": true,
		"data":    allExpenses,
		"count":   len(allExpenses),
	})
}

func GetExpensesByCategory(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	category := params["category"]

	expenses := database.GetExpensesByCategory(category)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    expenses,
		"count":   len(expenses),
	})
}

func CalculateTotal(w http.ResponseWriter, r *http.Request) {
	total := database.CalculateTotal()
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]float64{
		"total": total,
	})

}
