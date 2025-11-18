# DBMS Lab Report
## Blood Bank Management System - Crimson Hope

---

## Table of Contents
1. [Introduction](#introduction)
2. [System Overview](#system-overview)
3. [Entity-Relationship (ER) Diagram](#entity-relationship-er-diagram)
4. [Database Schema](#database-schema)
5. [Table Definitions](#table-definitions)
6. [Relationships](#relationships)
7. [Sample Queries](#sample-queries)
8. [Normalization](#normalization)
9. [Conclusion](#conclusion)

---

## 1. Introduction

### Project Title
**Crimson Hope - Blood Bank Management System**

### Objective
To design and implement a comprehensive database management system for managing blood banks, donors, blood inventory, donations, and blood requests.

### Technologies Used
- **Database Management System:** MySQL 9.5+
- **Backend:** Go (Golang)
- **Query Language:** SQL
- **Development Tools:** phpMyAdmin, MySQL Workbench

---

## 2. System Overview

### Purpose
The Blood Bank Management System is designed to:
- Manage user registrations and profiles
- Track blood inventory across multiple blood banks
- Record blood donations
- Handle blood requests from patients
- Facilitate donor searches based on blood group and location

### Key Features
1. User Authentication and Authorization
2. Blood Bank Information Management
3. Blood Unit Inventory Tracking
4. Donation History Recording
5. Blood Request Management
6. Donor Search Functionality
7. Profile Management with Upload Support

---

## 3. Entity-Relationship (ER) Diagram

### ER Diagram

```
                    ┌─────────────────────────┐
                    │       USERS             │
                    ├─────────────────────────┤
                    │ PK: id                  │
                    │     name                │
                    │     email (UNIQUE)      │
                    │     password_hash       │
                    │     contact_number      │
                    │     blood_group         │
                    │     profile_picture     │
                    └────────┬────────────────┘
                             │
                             │
                ┌────────────┴────────────┐
                │ 1                       │ 1
                │                         │
                │ M                       │ M
                │                         │
      ┌─────────▼──────────┐    ┌────────▼───────────┐
      │   DONATIONS        │    │  BLOOD_REQUESTS    │
      ├────────────────────┤    ├────────────────────┤
      │ PK: id             │    │ PK: id             │
      │ FK: user_id        │    │ FK: user_id        │
      │ FK: blood_bank_id  │    │     blood_group    │
      │     date           │    │     location       │
      └─────────┬──────────┘    │     date_needed    │
                │               │     created_at     │
                │ M             └────────────────────┘
                │
                │ 1
                │
      ┌─────────▼──────────┐
      │   BLOOD_BANKS      │
      ├────────────────────┤
      │ PK: id             │
      │     name           │
      │     contact_number │
      │     location       │
      │     open_hours     │
      └─────────┬──────────┘
                │
                │ 1
                │
                │ M
                │
      ┌─────────▼──────────┐
      │   BLOOD_UNITS      │
      ├────────────────────┤
      │ PK: id             │
      │ FK: blood_bank_id  │
      │     blood_group    │
      │     quantity       │
      └────────────────────┘
```

### Entity Descriptions

#### 1. USERS
- **Description:** Stores information about registered users (donors/patients)
- **Attributes:** 
  - id (Primary Key)
  - name, email, password_hash
  - contact_number, blood_group
  - profile_picture

#### 2. BLOOD_BANKS
- **Description:** Stores blood bank facility information
- **Attributes:**
  - id (Primary Key)
  - name, contact_number
  - location, open_hours

#### 3. BLOOD_UNITS
- **Description:** Tracks blood inventory at each blood bank
- **Attributes:**
  - id (Primary Key)
  - blood_bank_id (Foreign Key)
  - blood_group, quantity

#### 4. DONATIONS
- **Description:** Records blood donation transactions
- **Attributes:**
  - id (Primary Key)
  - user_id (Foreign Key)
  - blood_bank_id (Foreign Key)
  - date

#### 5. BLOOD_REQUESTS
- **Description:** Manages blood requests from patients
- **Attributes:**
  - id (Primary Key)
  - user_id (Foreign Key)
  - blood_group, location
  - date_needed, created_at

---

## 4. Database Schema

### Complete Schema Diagram

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     DATABASE: crimson_hope                              │
└─────────────────────────────────────────────────────────────────────────┘

┌──────────────────────────────┐
│          users               │
├──────────────────────────────┤
│ PK  id                  INT  │───┐
│     name         VARCHAR(100)│   │
│ UQ  email        VARCHAR(100)│   │
│     password_hash VARCHAR(255)   │
│     contact_number VARCHAR(20)   │
│     blood_group   VARCHAR(5) │   │
│     profile_picture VARCHAR(255) │
└──────────────────────────────┘   │
                                   │
         ┌─────────────────────────┼─────────────────────────┐
         │                         │                         │
         │                         │                         │
         ▼                         ▼                         │
┌────────────────────────┐  ┌─────────────────────────┐     │
│    donations           │  │   blood_requests        │     │
├────────────────────────┤  ├─────────────────────────┤     │
│ PK  id            INT  │  │ PK  id             INT  │     │
│ FK  user_id       INT  │──┘ FK  user_id        INT  │─────┘
│ FK  blood_bank_id INT  │──┐    blood_group VARCHAR(5)
│     date          DATE │  │    location    VARCHAR(255)
└────────────────────────┘  │    date_needed DATE     │
                            │    created_at  TIMESTAMP│
         │                  └─────────────────────────┘
         │
         │
         ▼
┌────────────────────────┐
│    blood_banks         │
├────────────────────────┤
│ PK  id            INT  │───┐
│     name     VARCHAR(100)  │
│     contact_number VARCHAR(20)
│     location  VARCHAR(255) │
│     open_hours VARCHAR(100)│
└────────────────────────┘   │
                             │
         │                   │
         │                   │
         ▼                   │
┌────────────────────────┐   │
│    blood_units         │   │
├────────────────────────┤   │
│ PK  id            INT  │   │
│ FK  blood_bank_id INT  │───┘
│     blood_group VARCHAR(5)
│     quantity      INT  │
└────────────────────────┘
```

### Schema Details with Constraints

```sql
-- Database: crimson_hope

TABLE: users
├── Columns:
│   ├── id               INT             AUTO_INCREMENT PRIMARY KEY
│   ├── name             VARCHAR(100)    NOT NULL
│   ├── email            VARCHAR(100)    NOT NULL UNIQUE
│   ├── password_hash    VARCHAR(255)    NOT NULL
│   ├── contact_number   VARCHAR(20)     NULL
│   ├── blood_group      VARCHAR(5)      NOT NULL
│   └── profile_picture  VARCHAR(255)    DEFAULT ''
├── Primary Key: id
├── Unique Key: email
└── Indexes: email (UNIQUE)

TABLE: blood_banks
├── Columns:
│   ├── id               INT             AUTO_INCREMENT PRIMARY KEY
│   ├── name             VARCHAR(100)    NOT NULL
│   ├── contact_number   VARCHAR(20)     NULL
│   ├── location         VARCHAR(255)    NOT NULL
│   └── open_hours       VARCHAR(100)    NOT NULL
└── Primary Key: id

TABLE: blood_units
├── Columns:
│   ├── id               INT             AUTO_INCREMENT PRIMARY KEY
│   ├── blood_bank_id    INT             NOT NULL
│   ├── blood_group      VARCHAR(5)      NOT NULL
│   └── quantity         INT             NOT NULL
├── Primary Key: id
├── Foreign Key: blood_bank_id REFERENCES blood_banks(id)
└── Indexes: blood_bank_id (FK)

TABLE: donations
├── Columns:
│   ├── id               INT             AUTO_INCREMENT PRIMARY KEY
│   ├── user_id          INT             NOT NULL
│   ├── blood_bank_id    INT             NOT NULL
│   └── date             DATE            NOT NULL
├── Primary Key: id
├── Foreign Keys:
│   ├── user_id REFERENCES users(id)
│   └── blood_bank_id REFERENCES blood_banks(id)
└── Indexes: user_id (FK), blood_bank_id (FK)

TABLE: blood_requests
├── Columns:
│   ├── id               INT             AUTO_INCREMENT PRIMARY KEY
│   ├── user_id          INT             NOT NULL
│   ├── blood_group      VARCHAR(5)      NOT NULL
│   ├── location         VARCHAR(255)    NOT NULL
│   ├── date_needed      DATE            NOT NULL
│   └── created_at       TIMESTAMP       DEFAULT CURRENT_TIMESTAMP
├── Primary Key: id
├── Foreign Key: user_id REFERENCES users(id)
└── Indexes: user_id (FK), created_at
```

### Relational Schema Notation

```
users(id, name, email*, password_hash, contact_number, blood_group, profile_picture)
  * Primary Key: id
  * Unique: email

blood_banks(id, name, contact_number, location, open_hours)
  * Primary Key: id

blood_units(id, blood_bank_id†, blood_group, quantity)
  * Primary Key: id
  * Foreign Key: blood_bank_id → blood_banks(id)

donations(id, user_id†, blood_bank_id†, date)
  * Primary Key: id
  * Foreign Key: user_id → users(id)
  * Foreign Key: blood_bank_id → blood_banks(id)

blood_requests(id, user_id†, blood_group, location, date_needed, created_at)
  * Primary Key: id
  * Foreign Key: user_id → users(id)

Legend:
  * = Unique constraint
  † = Foreign key
```

---

## 5. Table Definitions

### 5.1 Users Table

```sql
CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    contact_number VARCHAR(20),
    blood_group VARCHAR(5) NOT NULL,
    profile_picture VARCHAR(255) DEFAULT ''
);
```

**Purpose:** Stores user account information for both donors and patients.

**Constraints:**
- Primary Key: `id`
- Unique: `email`
- Not Null: `name`, `email`, `password_hash`, `blood_group`

**Sample Data:**
| id | name | email | blood_group |
|----|------|-------|-------------|
| 1 | John Doe | john@example.com | O+ |
| 2 | Jane Smith | jane@example.com | A+ |

---

### 5.2 Blood Banks Table

```sql
CREATE TABLE IF NOT EXISTS blood_banks (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    contact_number VARCHAR(20),
    location VARCHAR(255) NOT NULL,
    open_hours VARCHAR(100) NOT NULL
);
```

**Purpose:** Stores blood bank facility details.

**Constraints:**
- Primary Key: `id`
- Not Null: `name`, `location`, `open_hours`

**Sample Data:**
| id | name | location | open_hours |
|----|------|----------|------------|
| 1 | City Blood Bank | 123 Main St | Mon-Fri 8AM-8PM |
| 2 | Community Health Center | 456 Park Ave | Mon-Fri 7AM-7PM |

---

### 5.3 Blood Units Table

```sql
CREATE TABLE IF NOT EXISTS blood_units (
    id INT AUTO_INCREMENT PRIMARY KEY,
    blood_bank_id INT NOT NULL,
    blood_group VARCHAR(5) NOT NULL,
    quantity INT NOT NULL,
    FOREIGN KEY (blood_bank_id) REFERENCES blood_banks(id)
);
```

**Purpose:** Tracks blood inventory quantity by blood group at each blood bank.

**Constraints:**
- Primary Key: `id`
- Foreign Key: `blood_bank_id` → `blood_banks(id)`
- Not Null: `blood_bank_id`, `blood_group`, `quantity`

**Sample Data:**
| id | blood_bank_id | blood_group | quantity |
|----|---------------|-------------|----------|
| 1 | 1 | A+ | 15 |
| 2 | 1 | O+ | 20 |
| 3 | 2 | B+ | 12 |

---

### 5.4 Donations Table

```sql
CREATE TABLE IF NOT EXISTS donations (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    blood_bank_id INT NOT NULL,
    date DATE NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id),
    FOREIGN KEY (blood_bank_id) REFERENCES blood_banks(id)
);
```

**Purpose:** Records blood donation transactions.

**Constraints:**
- Primary Key: `id`
- Foreign Keys: 
  - `user_id` → `users(id)`
  - `blood_bank_id` → `blood_banks(id)`
- Not Null: `user_id`, `blood_bank_id`, `date`

**Sample Data:**
| id | user_id | blood_bank_id | date |
|----|---------|---------------|------|
| 1 | 1 | 1 | 2024-11-15 |
| 2 | 2 | 1 | 2024-11-16 |

---

### 5.5 Blood Requests Table

```sql
CREATE TABLE IF NOT EXISTS blood_requests (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    blood_group VARCHAR(5) NOT NULL,
    location VARCHAR(255) NOT NULL,
    date_needed DATE NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

**Purpose:** Manages blood requests from patients.

**Constraints:**
- Primary Key: `id`
- Foreign Key: `user_id` → `users(id)`
- Not Null: `user_id`, `blood_group`, `location`, `date_needed`
- Default: `created_at` = CURRENT_TIMESTAMP

**Sample Data:**
| id | user_id | blood_group | location | date_needed |
|----|---------|-------------|----------|-------------|
| 1 | 3 | O+ | Downtown | 2024-11-20 |
| 2 | 4 | A- | Midtown | 2024-11-22 |

---

## 6. Relationships

### 6.1 One-to-Many Relationships

#### users → donations (1:M)
- One user can make multiple donations
- Each donation belongs to one user
- **Relationship Type:** One-to-Many
- **Cardinality:** 1:N

#### users → blood_requests (1:M)
- One user can create multiple blood requests
- Each request belongs to one user
- **Relationship Type:** One-to-Many
- **Cardinality:** 1:N

#### blood_banks → blood_units (1:M)
- One blood bank has multiple blood units (different blood groups)
- Each blood unit belongs to one blood bank
- **Relationship Type:** One-to-Many
- **Cardinality:** 1:N

#### blood_banks → donations (1:M)
- One blood bank receives multiple donations
- Each donation is received by one blood bank
- **Relationship Type:** One-to-Many
- **Cardinality:** 1:N

### 6.2 Relationship Diagram

```
USERS (1) ──────── (M) DONATIONS (M) ──────── (1) BLOOD_BANKS
  │                                                      │
  │ (1)                                             (1)  │
  │                                                      │
  │ (M)                                             (M)  │
  │                                                      │
BLOOD_REQUESTS                                  BLOOD_UNITS
```

### 6.3 Referential Integrity

All foreign key constraints ensure:
- **ON DELETE:** Cascade or Restrict (implementation dependent)
- **ON UPDATE:** Cascade
- Data consistency across related tables
- Prevention of orphaned records

---

## 7. Sample Queries

### 7.1 View All Blood Inventory

```sql
SELECT 
    bb.name AS blood_bank_name,
    bb.location,
    bu.blood_group,
    bu.quantity
FROM blood_banks bb
INNER JOIN blood_units bu ON bb.id = bu.blood_bank_id
ORDER BY bb.name, bu.blood_group;
```

### 7.2 Find Donors by Blood Group

```sql
SELECT 
    u.name,
    u.email,
    u.contact_number,
    u.blood_group
FROM users u
WHERE u.blood_group = 'O+'
ORDER BY u.name;
```

### 7.3 View User's Donation History

```sql
SELECT 
    d.date,
    bb.name AS blood_bank,
    bb.location,
    u.blood_group
FROM donations d
INNER JOIN users u ON d.user_id = u.id
INNER JOIN blood_banks bb ON d.blood_bank_id = bb.id
WHERE u.id = 1
ORDER BY d.date DESC;
```

### 7.4 Total Blood Units by Blood Group

```sql
SELECT 
    blood_group,
    SUM(quantity) AS total_units
FROM blood_units
GROUP BY blood_group
ORDER BY total_units DESC;
```

### 7.5 Active Blood Requests

```sql
SELECT 
    br.blood_group,
    br.location,
    br.date_needed,
    u.name AS requester,
    u.contact_number
FROM blood_requests br
INNER JOIN users u ON br.user_id = u.id
WHERE br.date_needed >= CURDATE()
ORDER BY br.date_needed ASC;
```

### 7.6 Blood Bank with Low Stock

```sql
SELECT 
    bb.name,
    bb.location,
    bu.blood_group,
    bu.quantity
FROM blood_banks bb
INNER JOIN blood_units bu ON bb.id = bu.blood_bank_id
WHERE bu.quantity < 10
ORDER BY bu.quantity ASC;
```

### 7.7 Donation Statistics

```sql
SELECT 
    u.name,
    u.blood_group,
    COUNT(d.id) AS donation_count,
    MAX(d.date) AS last_donation
FROM users u
LEFT JOIN donations d ON u.id = d.user_id
GROUP BY u.id, u.name, u.blood_group
HAVING donation_count > 0
ORDER BY donation_count DESC;
```

---

## 8. Normalization

### Normalization Analysis

#### First Normal Form (1NF) ✓
- All tables have atomic values
- Each column contains only single values
- No repeating groups
- Each table has a primary key

#### Second Normal Form (2NF) ✓
- All tables are in 1NF
- All non-key attributes are fully dependent on primary key
- No partial dependencies

#### Third Normal Form (3NF) ✓
- All tables are in 2NF
- No transitive dependencies
- All non-key attributes depend only on primary key

### Normalization Examples:

**users table:**
- ✓ email is unique and not dependent on other non-key attributes
- ✓ blood_group is a characteristic of the user, not derived
- ✓ No multi-valued dependencies

**blood_units table:**
- ✓ quantity depends on both blood_bank_id and blood_group
- ✓ Separated from blood_banks to avoid redundancy
- ✓ Eliminates update anomalies

**donations table:**
- ✓ Junction table maintaining M:M relationship
- ✓ Only stores IDs and date, no redundant data
- ✓ Minimal data redundancy

---

## 9. Conclusion

### Summary
The Crimson Hope Blood Bank Management System successfully implements a normalized relational database that efficiently manages:
- User registrations and profiles
- Blood bank information
- Blood inventory tracking
- Donation records
- Blood requests

### Key Achievements
1. ✅ Proper database normalization (3NF)
2. ✅ Referential integrity with foreign keys
3. ✅ Efficient query performance
4. ✅ Scalable design
5. ✅ Data consistency and accuracy

### Database Statistics
- **Tables:** 5
- **Relationships:** 4 one-to-many
- **Primary Keys:** 5
- **Foreign Keys:** 5
- **Unique Constraints:** 1 (users.email)
- **Default Values:** 2
- **Auto-Increment Fields:** 5

### Sample Data Loaded
- Blood Banks: 4
- Blood Units: 24 (across all blood groups)
- Blood Groups Supported: 8 (A+, A-, B+, B-, AB+, AB-, O+, O-)

### Technical Implementation
- **Backend:** Go (Golang) with net/http
- **Database:** MySQL 9.5+
- **ORM:** Custom database models
- **Security:** Password hashing, session management
- **File Upload:** Profile picture support

### Future Enhancements
1. Add appointment scheduling table
2. Implement blood expiry tracking
3. Add notification system table
4. Create audit logs table
5. Add inventory alerts table
6. Implement blood compatibility checking
7. Add emergency request priority system

---

## Appendix

### A. Blood Groups Supported
- A+ (A Positive)
- A- (A Negative)
- B+ (B Positive)
- B- (B Negative)
- AB+ (AB Positive)
- AB- (AB Negative)
- O+ (O Positive)
- O- (O Negative)

### B. SQL Commands Used
- **DDL:** CREATE DATABASE, CREATE TABLE
- **DML:** INSERT INTO, SELECT, UPDATE, DELETE
- **Constraints:** PRIMARY KEY, FOREIGN KEY, UNIQUE, NOT NULL, DEFAULT
- **Clauses:** WHERE, JOIN, GROUP BY, HAVING, ORDER BY, LIMIT
- **Functions:** COUNT(), SUM(), MAX(), CURDATE(), CURRENT_TIMESTAMP
- **Data Types:** INT, VARCHAR, DATE, TIMESTAMP, AUTO_INCREMENT

### C. Data Types Summary
| Data Type | Usage | Example |
|-----------|-------|---------|
| INT | IDs, quantities | user_id, quantity |
| VARCHAR(n) | Text fields | name, email, location |
| DATE | Dates | donation_date, date_needed |
| TIMESTAMP | Auto timestamps | created_at |
| AUTO_INCREMENT | Auto IDs | All primary keys |

---

**Project:** Crimson Hope Blood Bank Management System  
**Database:** MySQL 9.5+  
**Date:** November 17, 2025  
**Version:** 1.0  
**Author:** Blood Bank Development Team

---