.PHONY: help build run stop clean dev mysql-start mysql-stop phpmyadmin install

help: ## Show this help message
	@echo "Crimson Hope - Blood Bank Management System"
	@echo ""
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

install: ## Install dependencies
	@echo "Installing Go dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies installed"

build: ## Build the application
	@echo "Building Crimson Hope..."
	go build -o crimson-hope
	@echo "✅ Build complete: ./crimson-hope"

run: build ## Build and run the application
	@echo "Starting Crimson Hope on http://localhost:8080"
	./crimson-hope

dev: ## Run in development mode (rebuild on changes)
	@echo "Starting in development mode..."
	@echo "Server will run on http://localhost:8080"
	./crimson-hope

stop: ## Stop the running application
	@echo "Stopping Crimson Hope..."
	@pkill -f crimson-hope || true
	@echo "✅ Application stopped"

mysql-start: ## Start MySQL server
	@echo "Starting MySQL server..."
	@/opt/homebrew/opt/mysql/bin/mysql.server start || mysql.server start
	@echo "✅ MySQL server started"

mysql-stop: ## Stop MySQL server
	@echo "Stopping MySQL server..."
	@/opt/homebrew/opt/mysql/bin/mysql.server stop || mysql.server stop
	@echo "✅ MySQL server stopped"

mysql-status: ## Check MySQL server status
	@/opt/homebrew/opt/mysql/bin/mysql.server status || mysql.server status

db-init: ## Initialize database with tables and sample data
	@echo "Initializing database..."
	@mysql -u root < init.sql
	@echo "✅ Database initialized with tables and sample data"

db-reset: ## Drop and recreate database (WARNING: deletes all data)
	@echo "⚠️  This will delete all data in crimson_hope database"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		mysql -u root -e "DROP DATABASE IF EXISTS crimson_hope;" && \
		mysql -u root < init.sql && \
		echo "✅ Database reset complete"; \
	else \
		echo "❌ Database reset cancelled"; \
	fi

db-shell: ## Open MySQL shell for crimson_hope database
	@mysql -u root crimson_hope

phpmyadmin: ## Start phpMyAdmin on http://localhost:8082
	@echo "Starting phpMyAdmin on http://localhost:8082"
	@echo "Login with username: root (no password)"
	@cd /opt/homebrew/share/phpmyadmin && php -S 0.0.0.0:8082 &
	@sleep 2
	@open http://localhost:8082 || echo "Open http://localhost:8082 in your browser"

phpmyadmin-stop: ## Stop phpMyAdmin
	@pkill -f "php -S.*8082" || true
	@echo "✅ phpMyAdmin stopped"

logs: ## Show application logs
	@echo "Application logs (if any)..."

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -f crimson-hope
	@echo "✅ Clean complete"

all: mysql-start build run ## Start MySQL, build, and run the application

restart: stop run ## Restart the application

status: ## Show status of all services
	@echo "=== Service Status ==="
	@echo ""
	@echo "MySQL:"
	@/opt/homebrew/opt/mysql/bin/mysql.server status || echo "MySQL not running"
	@echo ""
	@echo "Crimson Hope:"
	@pgrep -f crimson-hope > /dev/null && echo "Running on http://localhost:8080" || echo "Not running"
	@echo ""
	@echo "phpMyAdmin:"
	@pgrep -f "php -S.*8082" > /dev/null && echo "Running on http://localhost:8082" || echo "Not running"
