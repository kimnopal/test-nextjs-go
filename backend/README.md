# Menu Management API

> 🚀 **Technical Test Implementation** - A production-ready RESTful API for managing hierarchical menu structures

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=flat)](https://gofiber.io/)
[![GORM](https://img.shields.io/badge/GORM-Latest-00ADD8?style=flat)](https://gorm.io/)
[![Status](https://img.shields.io/badge/Status-Complete-success?style=flat)](.)

## 📋 Quick Links

- 📖 **[START HERE](START_HERE.md)** - Quick start guide untuk memulai
- 📊 **[PROJECT SUMMARY](PROJECT_SUMMARY.md)** - Overview lengkap project
- ✅ **[CHECKLIST](CHECKLIST.md)** - Verifikasi requirements
- 🏗️ **[IMPLEMENTATION](IMPLEMENTATION_SUMMARY.md)** - Detail implementasi
- 🔌 **[API DOCS](API_DOCUMENTATION.md)** - API reference lengkap

## ✨ Features

### Core Features (100% Complete)

- ✅ **CRUD operations** for menu items
- ✅ **Hierarchical parent-child** relationships
- ✅ **Automatic depth** calculation
- ✅ **Tree structure** response
- ✅ **Cascade delete** for children
- ✅ **Input validation** and error handling
- ✅ **PostgreSQL & MySQL** support
- ✅ **Swagger/OpenAPI** documentation
- ✅ **Clean architecture** (repository, service, handler layers)

### Bonus Features (100% Complete)

- ✅ **Move menu** items between different parents
- ✅ **Reorder menu** items within the same level
- ✅ **Circular reference** prevention
- ✅ **Automatic depth update** for descendants

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12+ or MySQL 8+
- Make (optional)

## Installation

1. Clone the repository

```bash
git clone <repository-url>
cd backend
```

2. Install dependencies

```bash
go mod download
```

3. Configure environment variables

```bash
cp .env.example .env
# Edit .env with your database credentials
```

4. Run the application

```bash
go run cmd/main.go
```

The server will start on `http://localhost:3000`

## API Documentation

Once the server is running, access the Swagger documentation at:

```
http://localhost:8000/swagger/
```

## API Endpoints

| Method | Endpoint                 | Description                         |
| ------ | ------------------------ | ----------------------------------- |
| GET    | `/api/menus`             | Get all menu items (tree structure) |
| GET    | `/api/menus/:id`         | Get single menu item                |
| POST   | `/api/menus`             | Create new menu item                |
| PUT    | `/api/menus/:id`         | Update menu item                    |
| DELETE | `/api/menus/:id`         | Delete menu item (and children)     |
| PATCH  | `/api/menus/:id/move`    | Move menu item to different parent  |
| PATCH  | `/api/menus/:id/reorder` | Reorder menu item within same level |

## Project Structure

```
.
├── cmd/
│   └── main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration
│   ├── database/               # Database connection
│   ├── models/                 # Data models
│   ├── repository/             # Data access layer
│   ├── service/                # Business logic layer
│   ├── handler/                # HTTP handlers
│   ├── dto/                    # Data transfer objects
│   └── middleware/             # Middleware functions
├── docs/                       # Swagger documentation
├── go.mod
├── go.sum
├── .env.example
└── README.md
```

## Database Schema

```sql
CREATE TABLE menus (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    parent_id UUID REFERENCES menus(id) ON DELETE CASCADE,
    depth INTEGER NOT NULL DEFAULT 0,
    order_index INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP
);
```

## Testing

```bash
# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
```
