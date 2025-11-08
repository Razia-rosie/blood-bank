package models

import (
	"database/sql"
	"time"
)

func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

func Now() time.Time {
	return time.Now()
}

type BloodRequest struct {
	ID           int
	UserID       int
	BloodGroup   string
	Location     string
	DateNeeded   time.Time
	CreatedAt    time.Time
	ContactNumber string
}

func GetAllBloodRequests(bloodGroup string) ([]BloodRequest, error) {
	query := `
		SELECT br.id, br.user_id, br.blood_group, br.location, br.date_needed, br.created_at, u.contact_number
		FROM blood_requests br
		JOIN users u ON br.user_id = u.id
		WHERE br.date_needed >= CURDATE()
	`
	
	var rows *sql.Rows
	var err error
	
	if bloodGroup != "" {
		query += " AND br.blood_group = ?"
		rows, err = DB.Query(query+" ORDER BY br.date_needed ASC", bloodGroup)
	} else {
		rows, err = DB.Query(query + " ORDER BY br.date_needed ASC")
	}
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var requests []BloodRequest
	for rows.Next() {
		var req BloodRequest
		if err := rows.Scan(&req.ID, &req.UserID, &req.BloodGroup, &req.Location, &req.DateNeeded, &req.CreatedAt, &req.ContactNumber); err != nil {
			return nil, err
		}
		requests = append(requests, req)
	}
	return requests, nil
}

func CreateBloodRequest(userID int, bloodGroup, location string, dateNeeded time.Time) error {
	_, err := DB.Exec("INSERT INTO blood_requests (user_id, blood_group, location, date_needed) VALUES (?, ?, ?, ?)",
		userID, bloodGroup, location, dateNeeded)
	return err
}
