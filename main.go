package main

import (
	"blood-bank/handlers"
	"blood-bank/models"
	"log"
	"net/http"
)

func main() {
	// Initialize database
	models.InitDB()
	defer models.CloseDB()

	// Initialize templates
	handlers.InitTemplates()

	// Static files
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)
	http.HandleFunc("/profile", handlers.RequireAuth(handlers.ProfileHandler))
	http.HandleFunc("/profile/edit", handlers.RequireAuth(handlers.EditProfileHandler))
	http.HandleFunc("/blood-bank", handlers.RequireAuth(handlers.BloodBankHandler))
	http.HandleFunc("/donors", handlers.RequireAuth(handlers.DonorsHandler))
	http.HandleFunc("/blood-requests", handlers.RequireAuth(handlers.BloodRequestsHandler))
	http.HandleFunc("/new-request", handlers.RequireAuth(handlers.NewBloodRequestHandler))
	http.HandleFunc("/donate-blood", handlers.RequireAuth(handlers.DonateBloodHandler))
	http.HandleFunc("/record-donation", handlers.RequireAuth(handlers.RecordDonationHandler))

	// Start server
	log.Println("Server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
