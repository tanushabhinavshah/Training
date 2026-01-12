package routes

import (
	"library-management/controllers"
	"net/http"
)

func SetupRoutes(controller *controllers.UserController) {
	http.HandleFunc("/health", controller.HealthCheck)

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if path == "/users"{
			switch r.Method {
			case http.MethodGet:
				controller.GetAllUsers(w, r)
			case http.MethodPost:
				controller.CreateUser(w, r)
			default:
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		} 
	})

	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		controller.GetUserByID(w, r)
	})
}