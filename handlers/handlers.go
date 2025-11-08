package handlers

import (
	"blood-bank/models"
	"net/http"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := GetUserID(r)
	
	var user *models.User
	if loggedIn {
		user, _ = models.GetUserByID(userID)
	}

	// Get blood requests for home page
	requests, _ := models.GetAllBloodRequests("")

	RenderTemplate(w, "home", map[string]interface{}{
		"User":     user,
		"LoggedIn": loggedIn,
		"Requests": requests,
	})
}

func BloodBankHandler(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := GetUserID(r)
	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, _ := models.GetUserByID(userID)
	bloodGroup := r.URL.Query().Get("blood_group")
	
	units, err := models.GetAllBloodUnits(bloodGroup)
	if err != nil {
		http.Error(w, "Error fetching blood units", http.StatusInternalServerError)
		return
	}

	RenderTemplate(w, "bloodbank", map[string]interface{}{
		"User":       user,
		"BloodUnits": units,
		"Filter":     bloodGroup,
	})
}

func DonorsHandler(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := GetUserID(r)
	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, _ := models.GetUserByID(userID)
	bloodGroup := r.URL.Query().Get("blood_group")
	
	donors, err := models.GetEligibleDonors(bloodGroup)
	if err != nil {
		http.Error(w, "Error fetching donors", http.StatusInternalServerError)
		return
	}

	RenderTemplate(w, "donors", map[string]interface{}{
		"User":   user,
		"Donors": donors,
		"Filter": bloodGroup,
	})
}

func BloodRequestsHandler(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := GetUserID(r)
	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, _ := models.GetUserByID(userID)
	bloodGroup := r.URL.Query().Get("blood_group")
	
	requests, err := models.GetAllBloodRequests(bloodGroup)
	if err != nil {
		http.Error(w, "Error fetching blood requests", http.StatusInternalServerError)
		return
	}

	RenderTemplate(w, "bloodrequests", map[string]interface{}{
		"User":     user,
		"Requests": requests,
		"Filter":   bloodGroup,
	})
}

func NewBloodRequestHandler(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := GetUserID(r)
	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method == "GET" {
		user, _ := models.GetUserByID(userID)
		RenderTemplate(w, "newrequest", map[string]interface{}{
			"User": user,
		})
		return
	}

	if r.Method == "POST" {
		bloodGroup := r.FormValue("blood_group")
		location := r.FormValue("location")
		dateNeeded := r.FormValue("date_needed")

		date, err := models.ParseDate(dateNeeded)
		if err != nil {
			http.Error(w, "Invalid date format", http.StatusBadRequest)
			return
		}

		err = models.CreateBloodRequest(userID, bloodGroup, location, date)
		if err != nil {
			http.Error(w, "Failed to create request", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/blood-requests", http.StatusSeeOther)
	}
}

func DonateBloodHandler(w http.ResponseWriter, r *http.Request) {
	userID, loggedIn := GetUserID(r)
	if !loggedIn {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	user, _ := models.GetUserByID(userID)
	bloodBanks, _ := models.GetAllBloodBanks()
	
	lastDonation, _ := models.GetLastDonation(userID)
	
	var warning string
	var eligibleDate string
	
	if lastDonation != nil {
		threeMonthsAfter := lastDonation.Date.AddDate(0, 3, 0)
		if threeMonthsAfter.After(models.Now()) {
			warning = "You have already donated blood recently."
			eligibleDate = threeMonthsAfter.Format("January 2, 2006")
		}
	}

	// Get today's date in YYYY-MM-DD format for the max attribute
	today := models.Now().Format("2006-01-02")

	RenderTemplate(w, "donateblood", map[string]interface{}{
		"User":         user,
		"BloodBanks":   bloodBanks,
		"Warning":      warning,
		"EligibleDate": eligibleDate,
		"Today":        today,
	})
}
