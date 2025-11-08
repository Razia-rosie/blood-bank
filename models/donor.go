package models

import (
	"database/sql"
	"time"
)

type Donor struct {
	ID             int
	Name           string
	BloodGroup     string
	ContactNumber  string
	ProfilePicture string
	LastDonation   *time.Time
}

func GetEligibleDonors(bloodGroup string) ([]Donor, error) {
	threeMonthsAgo := time.Now().AddDate(0, -3, 0)
	
	query := `
		SELECT DISTINCT u.id, u.name, u.blood_group, u.contact_number, u.profile_picture, MAX(d.date) as last_donation
		FROM users u
		LEFT JOIN donations d ON u.id = d.user_id
		GROUP BY u.id, u.name, u.blood_group, u.contact_number, u.profile_picture
		HAVING last_donation IS NULL OR last_donation <= ?
	`
	
	var rows *sql.Rows
	var err error
	
	if bloodGroup != "" {
		query = `
			SELECT DISTINCT u.id, u.name, u.blood_group, u.contact_number, u.profile_picture, MAX(d.date) as last_donation
			FROM users u
			LEFT JOIN donations d ON u.id = d.user_id
			WHERE u.blood_group = ?
			GROUP BY u.id, u.name, u.blood_group, u.contact_number, u.profile_picture
			HAVING last_donation IS NULL OR last_donation <= ?
		`
		rows, err = DB.Query(query, bloodGroup, threeMonthsAgo)
	} else {
		rows, err = DB.Query(query, threeMonthsAgo)
	}
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var donors []Donor
	for rows.Next() {
		var donor Donor
		var lastDonation *time.Time
		if err := rows.Scan(&donor.ID, &donor.Name, &donor.BloodGroup, &donor.ContactNumber, &donor.ProfilePicture, &lastDonation); err != nil {
			return nil, err
		}
		donor.LastDonation = lastDonation
		donors = append(donors, donor)
	}
	return donors, nil
}
