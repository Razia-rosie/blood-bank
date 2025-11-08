-- Create database
CREATE DATABASE IF NOT EXISTS crimson_hope;
USE crimson_hope;

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    contact_number VARCHAR(20),
    blood_group VARCHAR(5) NOT NULL,
    profile_picture VARCHAR(255) DEFAULT ''
);

-- Blood banks table
CREATE TABLE IF NOT EXISTS blood_banks (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_number VARCHAR(20),
    location VARCHAR(255) NOT NULL,
    open_hours VARCHAR(100) NOT NULL
);

-- Blood units table
CREATE TABLE IF NOT EXISTS blood_units (
    id INT AUTO_INCREMENT PRIMARY KEY,
    blood_bank_id INT NOT NULL,
    blood_group VARCHAR(5) NOT NULL,
    quantity INT NOT NULL,
    FOREIGN KEY (blood_bank_id) REFERENCES blood_banks(id)
);

-- Donations table
CREATE TABLE IF NOT EXISTS donations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    blood_bank_id INT NOT NULL,
    date DATE NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (blood_bank_id) REFERENCES blood_banks(id)
);

-- Blood requests table
CREATE TABLE IF NOT EXISTS blood_requests (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    blood_group VARCHAR(5) NOT NULL,
    location VARCHAR(255) NOT NULL,
    date_needed DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

-- Insert sample blood banks
INSERT INTO blood_banks (name, contact_number, location, open_hours) VALUES
('City Blood Bank', '555-0101', '123 Main St, Downtown', 'Mon-Fri 8AM-8PM, Sat 9AM-5PM'),
('Community Health Center', '555-0102', '456 Park Ave, Midtown', 'Mon-Fri 7AM-7PM'),
('Regional Medical Center', '555-0103', '789 Hospital Rd, Uptown', 'Daily 24/7'),
('Memorial Blood Center', '555-0104', '321 Oak St, Westside', 'Mon-Fri 8AM-6PM, Sat 9AM-3PM');

-- Insert sample blood units
INSERT INTO blood_units (blood_bank_id, blood_group, quantity) VALUES
(1, 'A+', 15),
(1, 'A-', 8),
(1, 'B+', 12),
(1, 'B-', 5),
(1, 'O+', 20),
(1, 'O-', 10),
(1, 'AB+', 7),
(1, 'AB-', 3),
(2, 'A+', 10),
(2, 'O+', 18),
(2, 'B+', 9),
(2, 'AB+', 6),
(3, 'A+', 25),
(3, 'A-', 12),
(3, 'B+', 14),
(3, 'B-', 8),
(3, 'O+', 30),
(3, 'O-', 15),
(3, 'AB+', 10),
(3, 'AB-', 5),
(4, 'O+', 22),
(4, 'A+', 16),
(4, 'B+', 11),
(4, 'AB+', 8);
