# Testing Guide

## Running Tests

### Run All Tests
```bash
go test ./...
# or
make test
```

### Run Tests with Coverage
```bash
go test -v -cover ./...
# or
make test-coverage
```

### Run Tests for Specific Package
```bash
go test -v ./internal/service/
```

### Run Specific Test
```bash
go test -v -run TestCreateMenu_Success ./internal/service/
```

## Test Structure

The project follows Go testing best practices:

```
internal/
├── service/
│   ├── menu_service.go
│   └── menu_service_test.go
├── repository/
│   └── menu_repository.go
└── handler/
    └── menu_handler.go
```

## Writing Tests

### Unit Tests

Unit tests are located in the same package as the code they test, with the `_test.go` suffix.

Example:
```go
func TestCreateMenu_Success(t *testing.T) {
    // Arrange
    repo := newMockMenuRepository()
    service := NewMenuService(repo)
    req := &dto.CreateMenuRequest{
        Name:     "Test Menu",
        ParentID: nil,
    }

    // Act
    menu, err := service.CreateMenu(req)

    // Assert
    if err != nil {
        t.Fatalf("Expected no error, got %v", err)
    }
    if menu.Name != "Test Menu" {
        t.Errorf("Expected name 'Test Menu', got '%s'", menu.Name)
    }
}
```

### Integration Tests

Integration tests should test the full stack including database operations.

Example structure:
```go
func TestIntegration_CreateAndRetrieveMenu(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)

    // Create repository, service, handler
    repo := repository.NewMenuRepository(db)
    service := service.NewMenuService(repo)

    // Test operations
    // ...
}
```

## Mock Objects

The project uses mock repositories for testing service layer:

```go
type mockMenuRepository struct {
    menus map[uuid.UUID]*models.Menu
}

func (m *mockMenuRepository) Create(menu *models.Menu) error {
    m.menus[menu.ID] = menu
    return nil
}
```

## Test Coverage Goals

- **Service Layer:** > 80% coverage
- **Repository Layer:** > 70% coverage
- **Handler Layer:** > 60% coverage

## Continuous Integration

Tests should be run automatically on:
- Every commit
- Before merging pull requests
- Before deployment

## Test Data

Use meaningful test data that represents real-world scenarios:

```go
testCases := []struct {
    name     string
    input    dto.CreateMenuRequest
    expected models.Menu
    wantErr  bool
}{
    {
        name: "Create root menu",
        input: dto.CreateMenuRequest{
            Name:     "System Management",
            ParentID: nil,
        },
        expected: models.Menu{
            Name:  "System Management",
            Depth: 0,
        },
        wantErr: false,
    },
    // More test cases...
}
```

## Best Practices

1. **Test Naming:** Use descriptive names that explain what is being tested
   - `TestCreateMenu_Success`
   - `TestCreateMenu_WithInvalidParent`
   - `TestCreateMenu_WithCircularReference`

2. **Arrange-Act-Assert:** Structure tests clearly
   ```go
   // Arrange
   setup()
   
   // Act
   result := functionUnderTest()
   
   // Assert
   verify(result)
   ```

3. **Table-Driven Tests:** Use for multiple similar test cases
   ```go
   testCases := []struct {
       name string
       // ...
   }{
       // test cases
   }
   for _, tc := range testCases {
       t.Run(tc.name, func(t *testing.T) {
           // test logic
       })
   }
   ```

4. **Clean Up:** Always clean up resources
   ```go
   defer cleanup()
   ```

5. **Isolation:** Tests should not depend on each other

6. **Fast:** Keep tests fast by using mocks for external dependencies

## Common Test Scenarios

### Testing CRUD Operations
- Create with valid data
- Create with invalid data
- Read existing record
- Read non-existent record
- Update existing record
- Update non-existent record
- Delete existing record
- Delete non-existent record

### Testing Hierarchical Operations
- Create child menu
- Move menu to different parent
- Prevent circular references
- Update depth correctly
- Cascade delete children

### Testing Validation
- Required fields
- Field length limits
- Valid UUID format
- Parent existence

### Testing Error Handling
- Database connection errors
- Constraint violations
- Not found errors
- Validation errors

## Debugging Tests

### Verbose Output
```bash
go test -v ./...
```

### Run Single Test
```bash
go test -v -run TestCreateMenu_Success ./internal/service/
```

### Show Test Coverage
```bash
go test -cover ./...
```

### Generate Coverage Report
```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Example Test Commands

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run tests for specific package
go test ./internal/service/

# Run specific test
go test -run TestCreateMenu ./internal/service/

# Run tests with race detector
go test -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Benchmark tests
go test -bench=. ./...
```

