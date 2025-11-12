# Setup Guide

## Prerequisites

1. **Go 1.21+**

   ```bash
   go version
   ```

2. **PostgreSQL** or **MySQL**

   - PostgreSQL 12+
   - MySQL 8+

3. **Optional Tools**
   - Docker & Docker Compose (for easy database setup)
   - Air (for hot reload during development)
   - Swag (for generating Swagger docs)

## Installation Steps

### 1. Clone and Setup Project

```bash
cd backend
go mod download
```

### 2. Setup Database

#### Option A: Using Docker Compose (Recommended)

```bash
# Start PostgreSQL
docker-compose up -d postgres

# OR start MySQL
docker-compose up -d mysql
```

#### Option B: Manual Installation

**PostgreSQL:**

```bash
# Install PostgreSQL (Ubuntu/Debian)
sudo apt-get install postgresql postgresql-contrib

# Create database
sudo -u postgres createdb menu_management

# Or use make command
make db-create-postgres
```

**MySQL:**

```bash
# Install MySQL (Ubuntu/Debian)
sudo apt-get install mysql-server

# Create database
mysql -u root -p -e "CREATE DATABASE menu_management CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# Or use make command
make db-create-mysql
```

### 3. Configure Environment Variables

Copy the example environment file:

```bash
cp .env.example .env
```

Edit `.env` with your database credentials:

**For PostgreSQL:**

```env
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=menu_management
DB_SSLMODE=disable
```

**For MySQL:**

```env
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=root
DB_NAME=menu_management
```

### 4. Install Optional Tools

**Air (Hot Reload):**

```bash
go install github.com/cosmtrek/air@latest
```

**Swag (Swagger Generator):**

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### 5. Generate Swagger Documentation (Optional)

```bash
make swagger
# or
swag init -g cmd/main.go -o docs
```

### 6. Run the Application

**Standard Run:**

```bash
make run
# or
go run cmd/main.go
```

**With Hot Reload:**

```bash
make dev
# or
air
```

The server will start on `http://localhost:3000`

### 7. Access Swagger Documentation

Open your browser and navigate to:

```
http://localhost:3000/swagger/
```

## Testing the API

### Using HTTP Client

Use the provided `api-examples.http` file with REST Client extensions in VS Code or similar tools.

### Using cURL

**Create a menu:**

```bash
curl -X POST http://localhost:3000/api/menus \
  -H "Content-Type: application/json" \
  -d '{"name": "System Management"}'
```

**Get all menus:**

```bash
curl http://localhost:3000/api/menus
```

**Get menu by ID:**

```bash
curl http://localhost:3000/api/menus/{menu-id}
```

**Update menu:**

```bash
curl -X PUT http://localhost:3000/api/menus/{menu-id} \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Name", "parent_id": null}'
```

**Move menu:**

```bash
curl -X PATCH http://localhost:3000/api/menus/{menu-id}/move \
  -H "Content-Type: application/json" \
  -d '{"new_parent_id": "{parent-id}"}'
```

**Reorder menu:**

```bash
curl -X PATCH http://localhost:3000/api/menus/{menu-id}/reorder \
  -H "Content-Type: application/json" \
  -d '{"new_order_index": 0}'
```

**Delete menu:**

```bash
curl -X DELETE http://localhost:3000/api/menus/{menu-id}
```

## Project Structure

```
backend/
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   │   └── config.go
│   ├── database/               # Database connection
│   │   └── database.go
│   ├── models/                 # Data models
│   │   └── menu.go
│   ├── dto/                    # Data transfer objects
│   │   └── menu_dto.go
│   ├── repository/             # Data access layer
│   │   └── menu_repository.go
│   ├── service/                # Business logic layer
│   │   └── menu_service.go
│   ├── handler/                # HTTP handlers
│   │   └── menu_handler.go
│   └── middleware/             # Middleware functions
│       ├── logger.go
│       ├── cors.go
│       └── recover.go
├── docs/                       # Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── go.mod                      # Go module dependencies
├── go.sum                      # Go module checksums
├── .env                        # Environment variables
├── .env.example                # Example environment variables
├── .gitignore                  # Git ignore rules
├── .air.toml                   # Air configuration
├── Makefile                    # Make commands
├── docker-compose.yml          # Docker compose configuration
├── README.md                   # Project documentation
├── SETUP.md                    # This file
└── api-examples.http           # API request examples
```

## Available Make Commands

```bash
make run              # Run the application
make build            # Build the application
make test             # Run tests
make test-coverage    # Run tests with coverage
make clean            # Clean build artifacts
make swagger          # Generate swagger documentation
make install          # Install dependencies
make fmt              # Format code
make lint             # Run linter
make dev              # Run with hot reload
make db-create-postgres  # Create PostgreSQL database
make db-drop-postgres    # Drop PostgreSQL database
make db-create-mysql     # Create MySQL database
make db-drop-mysql       # Drop MySQL database
make help             # Show help
```

## Troubleshooting

### Database Connection Issues

1. **PostgreSQL:**

   - Check if PostgreSQL is running: `sudo systemctl status postgresql`
   - Verify credentials in `.env` file
   - Check if database exists: `psql -U postgres -l`

2. **MySQL:**
   - Check if MySQL is running: `sudo systemctl status mysql`
   - Verify credentials in `.env` file
   - Check if database exists: `mysql -u root -p -e "SHOW DATABASES;"`

### Port Already in Use

If port 3000 is already in use, change the `PORT` in `.env` file:

```env
PORT=8080
```

### Missing Dependencies

Run:

```bash
go mod download
go mod tidy
```

### Swagger Not Working

Regenerate Swagger documentation:

```bash
make swagger
```

## Development Tips

1. **Hot Reload:** Use `make dev` or `air` for automatic reloading during development
2. **Code Formatting:** Run `make fmt` before committing
3. **Testing:** Always run `make test` before pushing changes
4. **Database Reset:** Drop and recreate database if needed:
   ```bash
   make db-drop-postgres && make db-create-postgres
   # or
   make db-drop-mysql && make db-create-mysql
   ```

## Production Deployment

1. Build the application:

   ```bash
   make build
   ```

2. Set production environment variables in `.env`:

   ```env
   APP_ENV=production
   ```

3. Run the binary:
   ```bash
   ./bin/menu-api
   ```

## Support

For issues or questions, please refer to the README.md file or contact the development team.
