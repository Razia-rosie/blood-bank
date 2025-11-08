# Crimson Hope Technical Specification

## Overview
Crimson Hope is a blood bank management system built with Go (Golang) for the backend, MySQL for persistent storage, and Go templates with HTML/CSS for the frontend. The system is designed for simplicity, elegance, and ease of use.

## Architecture

- **Backend:** Go (Golang), using net/http for routing and handlers.
- **Frontend:** Go html/template package, static HTML, CSS (custom, with optional use of a lightweight framework like Bulma or Bootstrap for rapid prototyping).
- **Database:** MySQL, accessed via Go’s database/sql package and a suitable MySQL driver (e.g., go-sql-driver/mysql).
**Deployment:** Local-only. The app will run as a simple Go binary on your machine for proof-of-concept purposes. No containerization or cloud deployment required.

## Core Modules & Features

### 1. User Management
- Single user type.
- Profile: Name, contact number, email, blood group.
- Blood donation history: List of donations (date, location).
- Authentication: Simple session-based login (username/email + password).

### 2. Blood Bank
- List of available blood units by blood group.
- Filter by blood group.
- Each entry: blood group, blood bank name, contact number.

### 3. Donor Search
- List of donors eligible to donate (last donation ≥ 3 months ago).
- Donor info: name, profile picture (optional), blood group, contact number, last donation date.

### 4. Blood Request
- Form for requesting blood: blood group, location, date needed.
- Requests appear on "Blood in Need" page.

### 5. Blood in Need
- List of active blood requests.
- Each entry: blood group, contact number, location.

### 6. Donate Blood
- List of blood banks with donation schedule (e.g., Mon-Fri 8AM-8PM).
- If user donated within last 3 months, show warning with next eligible date.

## Database Schema (Simplified)


### MySQL Table Definitions

```sql
CREATE TABLE users (
	id INT AUTO_INCREMENT PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	email VARCHAR(100) NOT NULL UNIQUE,
	password_hash VARCHAR(255) NOT NULL,
	contact_number VARCHAR(20),
	blood_group VARCHAR(5) NOT NULL,
	profile_picture VARCHAR(255)
);

CREATE TABLE blood_banks (
	id INT AUTO_INCREMENT PRIMARY KEY,
	name VARCHAR(100) NOT NULL,
	contact_number VARCHAR(20),
	location VARCHAR(255) NOT NULL,
	open_hours VARCHAR(100) NOT NULL
);

CREATE TABLE blood_units (
	id INT AUTO_INCREMENT PRIMARY KEY,
	blood_bank_id INT NOT NULL,
	blood_group VARCHAR(5) NOT NULL,
	quantity INT NOT NULL,
	FOREIGN KEY (blood_bank_id) REFERENCES blood_banks(id)
);

CREATE TABLE donations (
	id INT AUTO_INCREMENT PRIMARY KEY,
	user_id INT NOT NULL,
	blood_bank_id INT NOT NULL,
	date DATE NOT NULL,
	FOREIGN KEY (user_id) REFERENCES users(id),
	FOREIGN KEY (blood_bank_id) REFERENCES blood_banks(id)
);

CREATE TABLE blood_requests (
	id INT AUTO_INCREMENT PRIMARY KEY,
	user_id INT NOT NULL,
	blood_group VARCHAR(5) NOT NULL,
	location VARCHAR(255) NOT NULL,
	date_needed DATE NOT NULL,
	created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
	FOREIGN KEY (user_id) REFERENCES users(id)
);
```

## Backend Endpoints (RESTful)

- `GET /`: Home page
- `GET /profile`: User profile
- `POST /profile/edit`: Edit profile
- `GET /blood-bank`: List blood units
- `GET /donors`: List eligible donors
- `GET /blood-requests`: List blood requests
- `POST /blood-request`: Submit blood request
- `GET /donate-blood`: Blood bank donation info
- `POST /donate-blood`: Record donation
- `GET /login`, `POST /login`, `GET /logout`
- Static assets: `/static/`

## Frontend

- Use Go templates for all pages.
- CSS: Custom, with focus on whitespace, typography, and minimal color palette for elegance.
- Responsive design for mobile and desktop.
- Forms: Simple, clear, with validation and error messages.

## UX Guidelines

- Minimal navigation, clear CTAs.
- List views: Card or table layout, easy to scan.
- Forms: Inline validation, clear labels.
- Warnings (e.g., donation cooldown): Prominent, but not intrusive.
- Profile/history: Timeline or list format.

## Security

- Passwords hashed (bcrypt).
- Input validation and sanitization.
- Session management (secure cookies).
- Prevent SQL injection (use prepared statements).

## Deployment

Build as a single Go binary.
Database is already running locally via XAMPP (MySQL on port 3306, username: root, no password). No additional setup required.
Configure the Go app to connect to MySQL using these credentials.
No Docker or containerization needed.

## Development Notes

- Use idiomatic Go (structs, interfaces, error handling).
- Modular code: separate packages for models, handlers, templates, static assets.
- Keep codebase clean and well-documented for maintainability.

---

This document provides all necessary technical details for a developer to begin implementation. If you need more detail on any section, let me know.