package models

import (
	"database/sql"
)

type BloodBank struct {
	ID            int
	Name          string
	ContactNumber string
	Location      string
	OpenHours     string
}

type BloodUnit struct {
	ID            int
	BloodBankID   int
	BloodGroup    string
	Quantity      int
	BloodBankName string
	ContactNumber string
}

func GetAllBloodBanks() ([]BloodBank, error) {
	rows, err := DB.Query("SELECT id, name, contact_number, location, open_hours FROM blood_banks")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bloodBanks []BloodBank
	for rows.Next() {
		var bb BloodBank
		if err := rows.Scan(&bb.ID, &bb.Name, &bb.ContactNumber, &bb.Location, &bb.OpenHours); err != nil {
			return nil, err
		}
		bloodBanks = append(bloodBanks, bb)
	}
	return bloodBanks, nil
}

func GetBloodBankByID(id int) (*BloodBank, error) {
	bb := &BloodBank{}
	err := DB.QueryRow("SELECT id, name, contact_number, location, open_hours FROM blood_banks WHERE id = ?", id).
		Scan(&bb.ID, &bb.Name, &bb.ContactNumber, &bb.Location, &bb.OpenHours)
	if err != nil {
		return nil, err
	}
	return bb, nil
}

func GetAllBloodUnits(bloodGroup string) ([]BloodUnit, error) {
	query := `
		SELECT bu.id, bu.blood_bank_id, bu.blood_group, bu.quantity, bb.name, bb.contact_number
		FROM blood_units bu
		JOIN blood_banks bb ON bu.blood_bank_id = bb.id
		WHERE bu.quantity > 0
	`
	
	var rows *sql.Rows
	var err error
	
	if bloodGroup != "" {
		query += " AND bu.blood_group = ?"
		rows, err = DB.Query(query, bloodGroup)
	} else {
		rows, err = DB.Query(query)
	}
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var units []BloodUnit
	for rows.Next() {
		var unit BloodUnit
		if err := rows.Scan(&unit.ID, &unit.BloodBankID, &unit.BloodGroup, &unit.Quantity, &unit.BloodBankName, &unit.ContactNumber); err != nil {
			return nil, err
		}
		units = append(units, unit)
	}
	return units, nil
}
