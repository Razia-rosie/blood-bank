package models

import (
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID             int
	Name           string
	Email          string
	PasswordHash   string
	ContactNumber  string
	BloodGroup     string
	ProfilePicture string
}

type Donation struct {
	ID          int
	UserID      int
	BloodBankID int
	Date        time.Time
	BloodBankName string
	Location    string
}

func GetUserByEmail(email string) (*User, error) {
	user := &User{}
	err := DB.QueryRow("SELECT id, name, email, password_hash, contact_number, blood_group, profile_picture FROM users WHERE email = ?", email).
		Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.ContactNumber, &user.BloodGroup, &user.ProfilePicture)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByID(id int) (*User, error) {
	user := &User{}
	err := DB.QueryRow("SELECT id, name, email, password_hash, contact_number, blood_group, profile_picture FROM users WHERE id = ?", id).
		Scan(&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.ContactNumber, &user.BloodGroup, &user.ProfilePicture)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func CreateUser(name, email, password, contactNumber, bloodGroup string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = DB.Exec("INSERT INTO users (name, email, password_hash, contact_number, blood_group, profile_picture) VALUES (?, ?, ?, ?, ?, '')",
		name, email, string(hashedPassword), contactNumber, bloodGroup)
	return err
}

func UpdateUser(userID int, name, contactNumber, bloodGroup string) error {
	_, err := DB.Exec("UPDATE users SET name = ?, contact_number = ?, blood_group = ? WHERE id = ?",
		name, contactNumber, bloodGroup, userID)
	return err
}

func UpdateUserWithPicture(userID int, name, contactNumber, bloodGroup, profilePicture string) error {
	_, err := DB.Exec("UPDATE users SET name = ?, contact_number = ?, blood_group = ?, profile_picture = ? WHERE id = ?",
		name, contactNumber, bloodGroup, profilePicture, userID)
	return err
}

func VerifyPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func GetUserDonations(userID int) ([]Donation, error) {
	rows, err := DB.Query(`
		SELECT d.id, d.user_id, d.blood_bank_id, d.date, b.name, b.location
		FROM donations d
		JOIN blood_banks b ON d.blood_bank_id = b.id
		WHERE d.user_id = ?
		ORDER BY d.date DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var donations []Donation
	for rows.Next() {
		var d Donation
		if err := rows.Scan(&d.ID, &d.UserID, &d.BloodBankID, &d.Date, &d.BloodBankName, &d.Location); err != nil {
			return nil, err
		}
		donations = append(donations, d)
	}
	return donations, nil
}

func GetLastDonation(userID int) (*Donation, error) {
	donation := &Donation{}
	err := DB.QueryRow(`
		SELECT d.id, d.user_id, d.blood_bank_id, d.date, b.name, b.location
		FROM donations d
		JOIN blood_banks b ON d.blood_bank_id = b.id
		WHERE d.user_id = ?
		ORDER BY d.date DESC
		LIMIT 1
	`, userID).Scan(&donation.ID, &donation.UserID, &donation.BloodBankID, &donation.Date, &donation.BloodBankName, &donation.Location)
	
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return donation, nil
}

func CreateDonation(userID, bloodBankID int, date time.Time) error {
	_, err := DB.Exec("INSERT INTO donations (user_id, blood_bank_id, date) VALUES (?, ?, ?)",
		userID, bloodBankID, date)
	return err
}
