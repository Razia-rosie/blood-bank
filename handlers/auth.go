package handlers

import (
	"blood-bank/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gorilla/sessions"
)

var store = sessions.NewCookieStore([]byte("crimson-hope-secret-key-change-in-production"))

func init() {
	store.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7, // 7 days
		HttpOnly: true,
	}
}

func GetSession(r *http.Request) (*sessions.Session, error) {
	return store.Get(r, "crimson-hope-session")
}

func GetUserID(r *http.Request) (int, bool) {
	session, err := GetSession(r)
	if err != nil {
		return 0, false
	}
	userID, ok := session.Values["user_id"].(int)
	return userID, ok
}

func RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ok := GetUserID(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// Check if already logged in
		if _, ok := GetUserID(r); ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		RenderTemplate(w, "login", nil)
		return
	}

	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		user, err := models.GetUserByEmail(email)
		if err != nil || !models.VerifyPassword(user.PasswordHash, password) {
			RenderTemplate(w, "login", map[string]interface{}{
				"Error": "Invalid email or password",
			})
			return
		}

		session, _ := GetSession(r)
		session.Values["user_id"] = user.ID
		session.Save(r, w)

		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		RenderTemplate(w, "register", nil)
		return
	}

	if r.Method == "POST" {
		name := r.FormValue("name")
		email := r.FormValue("email")
		password := r.FormValue("password")
		contactNumber := r.FormValue("contact_number")
		bloodGroup := r.FormValue("blood_group")

		err := models.CreateUser(name, email, password, contactNumber, bloodGroup)
		if err != nil {
			RenderTemplate(w, "register", map[string]interface{}{
				"Error": "Email already exists or registration failed",
			})
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	session, _ := GetSession(r)
	session.Values["user_id"] = nil
	session.Options.MaxAge = -1
	session.Save(r, w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := GetUserID(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, err := models.GetUserByID(userID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	donations, _ := models.GetUserDonations(userID)

	RenderTemplate(w, "profile", map[string]interface{}{
		"User":      user,
		"Donations": donations,
	})
}

func EditProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/profile", http.StatusSeeOther)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Parse multipart form for file upload (max 10MB)
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Failed to parse form", http.StatusBadRequest)
		return
	}

	name := r.FormValue("name")
	contactNumber := r.FormValue("contact_number")
	bloodGroup := r.FormValue("blood_group")

	// Handle profile picture upload
	file, header, err := r.FormFile("profile_picture")
	if err == nil {
		// File was uploaded
		defer file.Close()

		// Create uploads directory if it doesn't exist
		os.MkdirAll("./static/uploads", os.ModePerm)

		// Generate unique filename
		ext := filepath.Ext(header.Filename)
		filename := fmt.Sprintf("%d_%d%s", userID, time.Now().Unix(), ext)
		filepath := filepath.Join("./static/uploads", filename)

		// Save file
		dst, err := os.Create(filepath)
		if err != nil {
			http.Error(w, "Failed to save file", http.StatusInternalServerError)
			return
		}
		defer dst.Close()

		if _, err := io.Copy(dst, file); err != nil {
			http.Error(w, "Failed to save file", http.StatusInternalServerError)
			return
		}

		// Update user with profile picture
		profilePicURL := "/static/uploads/" + filename
		err = models.UpdateUserWithPicture(userID, name, contactNumber, bloodGroup, profilePicURL)
	} else {
		// No file uploaded, update without picture
		err = models.UpdateUser(userID, name, contactNumber, bloodGroup)
	}

	if err != nil {
		http.Error(w, "Failed to update profile", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func RecordDonationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Redirect(w, r, "/donate-blood", http.StatusSeeOther)
		return
	}

	userID, ok := GetUserID(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	bloodBankID := r.FormValue("blood_bank_id")
	dateStr := r.FormValue("date")

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		http.Error(w, "Invalid date format", http.StatusBadRequest)
		return
	}

	// Validate that donation date is not in the future
	if date.After(time.Now()) {
		user, _ := models.GetUserByID(userID)
		bloodBanks, _ := models.GetAllBloodBanks()
		lastDonation, _ := models.GetLastDonation(userID)
		
		var warning string
		var eligibleDate string
		if lastDonation != nil {
			threeMonthsAfter := lastDonation.Date.AddDate(0, 3, 0)
			if threeMonthsAfter.After(time.Now()) {
				warning = "You have already donated blood recently."
				eligibleDate = threeMonthsAfter.Format("January 2, 2006")
			}
		}

		RenderTemplate(w, "donateblood", map[string]interface{}{
			"User":         user,
			"BloodBanks":   bloodBanks,
			"Warning":      warning,
			"EligibleDate": eligibleDate,
			"Error":        "Donation date cannot be in the future. Please select today's date or an earlier date.",
		})
		return
	}

	var bbID int
	if bloodBankID != "" {
		_, err := models.GetBloodBankByID(0) // Just to validate
		if err == nil {
			// Convert string to int
			for _, bb := range mustGetBloodBanks() {
				if bloodBankID == string(rune(bb.ID)) || bloodBankID == string(bb.ID) {
					bbID = bb.ID
					break
				}
			}
		}
	}

	if bbID == 0 {
		// Get first blood bank as default
		banks := mustGetBloodBanks()
		if len(banks) > 0 {
			bbID = banks[0].ID
		}
	}

	err = models.CreateDonation(userID, bbID, date)
	if err != nil {
		http.Error(w, "Failed to record donation", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/profile", http.StatusSeeOther)
}

func mustGetBloodBanks() []models.BloodBank {
	banks, _ := models.GetAllBloodBanks()
	return banks
}
