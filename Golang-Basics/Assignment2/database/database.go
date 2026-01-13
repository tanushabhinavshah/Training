package database

import (
	"expense-tracker/models"
	"strings"
	"sync"
)

var (
	Expenses 	[]models.Expense
	NextID		= 1
	mutex		= &sync.Mutex{}
)

func AddExpense(expense models.Expense) models.Expense {
	mutex.Lock()
	defer mutex.Unlock()

	expense.ID = NextID
	NextID++
	Expenses = append(Expenses, expense)
	return expense
}

func GetAllExpenses() []models.Expense {
	mutex.Lock()
	defer mutex.Unlock()

	return Expenses
}

func GetExpensesByCategory(category string) []models.Expense {
	mutex.Lock()
	defer mutex.Unlock()

	var filtered []models.Expense
	for _, expense := range Expenses {
		//if strings.ToLower(category) == strings.ToLower(expense.Category) { // allocates new strings every iteration, hence inefficient
		if strings.EqualFold(category, expense.Category) { // this is done because EqualFold method is more efficient
		filtered = append(filtered, expense)
		}
	}
	return filtered
}

func CalculateTotal() float64 {
	mutex.Lock()
	defer mutex.Unlock()

	var total float64 = 0
	for _, expense := range Expenses {
		total += expense.Amount
	}
	return total
}