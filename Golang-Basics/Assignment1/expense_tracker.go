package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Expense struct {
	ID          int
	Description string
	Amount      float64
	Category    string
	Date        time.Time
}

var expenses []Expense

var nextID int = 1

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		showMenu()

		fmt.Println("Enter your choice: ")
		scanner.Scan()
		choice := scanner.Text()

		switch choice {
		case "1":
			addExpense(scanner)
		case "2":
			viewExpenses()
		case "3":
			viewTotal()
		case "4":
			viewByCategory(scanner)
		case "5":
			fmt.Println("\nExiting the Expense Tracker!")
			return
		}
	}
}

func showMenu() {
	fmt.Println("\n======== Personal Expense Tracker ========")
	fmt.Println("1. Add Expense")
	fmt.Println("2. View All Expenses")
	fmt.Println("3. View Total Expenses")
	fmt.Println("4. View Expenses by Category")
	fmt.Println("5. Exit")
	fmt.Println("===========================================")
}

func addExpense(scanner *bufio.Scanner) {
	fmt.Println("\n --Adding New Expense-- ")

	fmt.Println("Enter amount: ")
	scanner.Scan()
	amountStr := scanner.Text()

	amount, err := strconv.ParseFloat(amountStr, 64)

	if err != nil || amount <= 0 {
		fmt.Println("Invalid amount! Enter a positive value!")
		return
	}

	fmt.Println("Enter expense description: ")
	scanner.Scan()
	description := scanner.Text()

	fmt.Print("Enter Category: ")
	scanner.Scan()
	category := scanner.Text()

	expense := Expense{
		ID:          nextID,
		Description: description,
		Amount:      amount,
		Category:    category,
		Date:        time.Now(),
	}

	expenses = append(expenses, expense)
	nextID++

	fmt.Println("\nExpense added successfully!")
}

func viewExpenses() {

	if len(expenses) == 0 {
		fmt.Println("There are no recorded expenses!")
		return
	}

	fmt.Printf("\n --All Expenses-- \n")

	fmt.Printf("%-5s %-20s %-12s %-15s %-20s\n", "ID", "Description", "Amount", "Category", "Date")
	fmt.Println(strings.Repeat("-", 75))

	for _, expense := range expenses {
		dateStr := expense.Date.Format("2006-01-02 15:04")
		fmt.Printf("%-5d %-20s ₹%-11.2f %-15s %-20s\n",
			expense.ID, expense.Description, expense.Amount, expense.Category, dateStr)
	}
}

func viewTotal() {
	if len(expenses) == 0 {
		fmt.Println("There are no recorded expenses!")
		return
	}

	fmt.Printf("\n --Total Expenses-- \n")

	var total float64 = 0

	for _, expense := range expenses {
		total += expense.Amount
	}

	fmt.Println("The total expense is: ", total)
	fmt.Println("Total no. of transactions: ", len(expenses))
}

func viewByCategory(scanner *bufio.Scanner) {
	if len(expenses) == 0 {
		fmt.Println("There are no recorded expenses!")
		return
	}

	fmt.Print("Enter Category: ")
	scanner.Scan()
	category := strings.ToLower(scanner.Text())

	fmt.Printf("\n --Expenses in Category '%s'-- \n", category)

	fmt.Printf("%-5s %-20s %-12s %-15s %-20s\n", "ID", "Description", "Amount", "Category", "Date")
	fmt.Println(strings.Repeat("-", 75))

	for _, expense := range expenses {
		if strings.Contains(strings.ToLower(expense.Category), category) {
			dateStr := expense.Date.Format("2006-01-02 15:04")
			fmt.Printf("%-5d %-20s ₹%-11.2f %-15s %-20s\n",
				expense.ID, expense.Description, expense.Amount, expense.Category, dateStr)

		}
	}

}
