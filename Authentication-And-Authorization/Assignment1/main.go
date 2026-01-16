// packages and imports
package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// constants and variables
var otp string

// data models
type User struct {
	username       string
	hashedPassword string
}

// storage
var users []User

// helper functions

// business logic

// handlers
func register(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "static/register.html")
		return
	} else if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")
		for _, u := range users {
			if u.username == username {
				log.Println("Username already exists!")
				http.Redirect(w, r, "/register", http.StatusSeeOther)
				return
			}
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 10)

		if err != nil {
			panic(err)
		}
		var user = User{
			username:       username,
			hashedPassword: string(hashedPassword),
		}
		users = append(users, user)
		log.Println("User Registered Successfully!")
		log.Println(users)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return

	} else {
		http.Error(w, "Invalid Method!", http.StatusBadRequest)
		return
	}
}

func login(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		http.ServeFile(w, r, "static/login.html")
		return
	} else if r.Method == http.MethodPost {
		username := r.FormValue("username")
		password := r.FormValue("password")

		for _, u := range users {
			if username == u.username {
				if bcrypt.CompareHashAndPassword([]byte(u.hashedPassword), []byte(password)) == nil {
					log.Println("Passwords match! Redirecting to MFA")
					http.Redirect(w, r, "/mfa", http.StatusSeeOther)
					return
				} else {
					log.Println("Wrong Password! Try again!")
					http.Redirect(w, r, "/login", http.StatusSeeOther)
					return
				}
			}
		}
		log.Println("User not registered!")
		http.Redirect(w, r, "/register", http.StatusSeeOther)
		return
	} else {
		http.Error(w, "Invalid Method!", http.StatusBadRequest)
		return
	}
}

func mfa(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		otpNum := rand.IntN(999999-100000) + 100000
		otp = fmt.Sprintf("%06d", otpNum)
		log.Println("OTP for MFA: ", otp)
		http.ServeFile(w, r, "static/mfa.html")
		return
	} else if r.Method == http.MethodPost {
		user_otp := r.FormValue("otp")
		if otp == user_otp {
			log.Println("MFA successful!")
			w.Write([]byte("MFA successful! User logged in!"))
		} else {
			log.Println("MFA failed! Login again!")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
	} else {
		http.Error(w, "Invalid Method!", http.StatusBadRequest)
		return
	}
}

// routes

// main
func main() {
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/mfa", mfa)
	port := ":8081"
	fmt.Println("Server listening on port", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
