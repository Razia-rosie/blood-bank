# Crimson Hope - Blood Bank Management System

A blood bank management system built with Go, MySQL, and HTML/CSS templates.

## Features

- User Authentication (Register/Login)
- Blood Bank Management - View available blood units
- Donor Search - Find eligible donors
- Blood Requests - Request and view blood needs
- Donate Blood - Record donations
- User Profile - View and edit profile with donation history
- Profile Picture Upload

## Prerequisites

- Go 1.25+ (automatically installed via Homebrew)
- MySQL 9.5+ (automatically installed via Homebrew)
- PHP 8.4+ (for phpMyAdmin, automatically installed via Homebrew)

## Quick Start

### 1. Start MySQL (if not running)
```bash
make mysql-start
```

### 2. Initialize Database
```bash
make db-init
```

### 3. Run the Application
```bash
make run
```

The application will be available at: **http://localhost:8080**

## Available Commands

Run `make help` to see all available commands:

```bash
make help              # Show all available commands
make install           # Install Go dependencies
make build             # Build the application
make run               # Build and run the application
make dev               # Run in development mode
make stop              # Stop the running application
make restart           # Restart the application

# Database commands
make mysql-start       # Start MySQL server
make mysql-stop        # Stop MySQL server
make mysql-status      # Check MySQL status
make db-init           # Initialize database with tables and sample data
make db-reset          # Reset database (WARNING: deletes all data)
make db-shell          # Open MySQL shell

# phpMyAdmin
make phpmyadmin        # Start phpMyAdmin on http://localhost:8082
make phpmyadmin-stop   # Stop phpMyAdmin

# Utilities
make status            # Show status of all services
make clean             # Clean build artifacts
make all               # Start MySQL, build, and run everything
```

## Manual Run (without make)

If you prefer to run manually:

```bash
# 1. Start MySQL
/opt/homebrew/opt/mysql/bin/mysql.server start

# 2. Initialize database (first time only)
mysql -u root < init.sql

# 3. Build the application
go build -o crimson-hope

# 4. Run the application
./crimson-hope
```

## Database Configuration

- **Host:** localhost
- **Port:** 3306
- **Username:** root
- **Password:** (no password)
- **Database:** crimson_hope

## Project Structure

```
blood-bank/
├── main.go              # Application entry point
├── models/              # Database models
│   ├── db.go           # Database connection
│   ├── user.go         # User & donation models
│   ├── bloodbank.go    # Blood bank models
│   ├── donor.go        # Donor search logic
│   └── bloodrequest.go # Blood request models
├── handlers/            # HTTP handlers
│   ├── template.go     # Template rendering
│   ├── auth.go         # Authentication handlers
│   └── handlers.go     # Core feature handlers
├── templates/           # HTML templates
│   ├── home.html
│   ├── login.html
│   ├── register.html
│   ├── profile.html
│   ├── bloodbank.html
│   ├── donors.html
│   ├── bloodrequests.html
│   ├── newrequest.html
│   └── donateblood.html
├── static/              # Static assets
│   ├── css/
│   │   └── style.css
│   └── uploads/        # Profile picture uploads
├── init.sql            # Database initialization
├── Makefile            # Build and run commands
├── go.mod              # Go dependencies
└── README.md           # This file
```

## Default Sample Data

The database is initialized with:
- 4 Blood Banks with different locations
- 24 Blood Units across all blood groups (A+, A-, B+, B-, AB+, AB-, O+, O-)
- Ready for user registration and donations

## Usage

1. **Register** - Create a new account at `/register`
2. **Login** - Login with your credentials
3. **Browse** - View blood banks, donors, and requests
4. **Request Blood** - Create a blood request when needed
5. **Donate** - Record your blood donations
6. **Profile** - View/edit your profile and donation history

## Development

To make changes to the application:

1. Edit the source files
2. Rebuild: `make build`
3. Restart: `make restart`

## Troubleshooting

### MySQL not connecting
```bash
make mysql-start
make mysql-status
```

### Database issues
```bash
make db-reset  # Resets database (deletes all data)
```

### Port already in use
```bash
make stop  # Stop the application
lsof -ti:8080 | xargs kill -9  # Force kill process on port 8080
```

### Check all services
```bash
make status
```

## License

Built for educational purposes.

## Author

Crimson Hope Blood Bank Management System
