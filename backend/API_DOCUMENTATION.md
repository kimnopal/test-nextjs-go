# API Documentation

## Base URL

```
http://localhost:3000
```

## Authentication

Currently, the API does not require authentication. In production, you should implement JWT or OAuth2.

## Response Format

### Success Response

```json
{
  "message": "Operation successful",
  "data": { ... }
}
```

### Error Response

```json
{
  "error": "Error Type",
  "message": "Error description",
  "details": "Additional error information"
}
```

## Endpoints

### 1. Health Check

**GET** `/health`

Check if the server is running.

**Response:**

```json
{
  "status": "ok",
  "message": "Server is running"
}
```

---

### 2. Get All Menus

**GET** `/api/menus`

Retrieve all menu items in a hierarchical tree structure.

**Response:**

```json
{
  "message": "Menus retrieved successfully",
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "System Management",
      "parent_id": null,
      "depth": 0,
      "order_index": 0,
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z",
      "children": [
        {
          "id": "550e8400-e29b-41d4-a716-446655440001",
          "name": "User Management",
          "parent_id": "550e8400-e29b-41d4-a716-446655440000",
          "depth": 1,
          "order_index": 0,
          "created_at": "2024-01-01T10:01:00Z",
          "updated_at": "2024-01-01T10:01:00Z",
          "children": []
        }
      ]
    }
  ]
}
```

---

### 3. Get Menu by ID

**GET** `/api/menus/:id`

Retrieve a single menu item by its ID.

**Parameters:**

- `id` (path, required): UUID of the menu item

**Response:**

```json
{
  "message": "Menu retrieved successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "System Management",
    "parent_id": null,
    "depth": 0,
    "order_index": 0,
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

**Error Responses:**

- `400 Bad Request`: Invalid UUID format
- `404 Not Found`: Menu not found

---

### 4. Create Menu

**POST** `/api/menus`

Create a new menu item.

**Request Body:**

```json
{
  "name": "System Management",
  "parent_id": null
}
```

**Fields:**

- `name` (string, required): Name of the menu (1-255 characters)
- `parent_id` (string, optional): UUID of the parent menu (null for root level)

**Response:**

```json
{
  "message": "Menu created successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "System Management",
    "parent_id": null,
    "depth": 0,
    "order_index": 0,
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

**Error Responses:**

- `400 Bad Request`: Invalid request body or validation error
- `500 Internal Server Error`: Parent menu not found or database error

---

### 5. Update Menu

**PUT** `/api/menus/:id`

Update an existing menu item.

**Parameters:**

- `id` (path, required): UUID of the menu item

**Request Body:**

```json
{
  "name": "Updated System Management",
  "parent_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

**Fields:**

- `name` (string, required): New name of the menu (1-255 characters)
- `parent_id` (string, optional): New parent UUID (null for root level)

**Response:**

```json
{
  "message": "Menu updated successfully",
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "Updated System Management",
    "parent_id": "550e8400-e29b-41d4-a716-446655440001",
    "depth": 1,
    "order_index": 0,
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T11:00:00Z"
  }
}
```

**Error Responses:**

- `400 Bad Request`: Invalid UUID or validation error
- `404 Not Found`: Menu not found
- `500 Internal Server Error`: Parent not found, circular reference, or database error

**Notes:**

- Changing parent will automatically update depth for the menu and all its descendants
- Circular references are prevented (cannot set a descendant as parent)

---

### 6. Delete Menu

**DELETE** `/api/menus/:id`

Delete a menu item and all its children (cascade delete).

**Parameters:**

- `id` (path, required): UUID of the menu item

**Response:**

```json
{
  "message": "Menu deleted successfully"
}
```

**Error Responses:**

- `400 Bad Request`: Invalid UUID format
- `404 Not Found`: Menu not found
- `500 Internal Server Error`: Database error

**Notes:**

- Deleting a menu will automatically delete all its children (cascade)
- This operation cannot be undone

---

### 7. Move Menu (Bonus Feature)

**PATCH** `/api/menus/:id/move`

Move a menu item to a different parent node.

**Parameters:**

- `id` (path, required): UUID of the menu item to move

**Request Body:**

```json
{
  "new_parent_id": "550e8400-e29b-41d4-a716-446655440002"
}
```

**Fields:**

- `new_parent_id` (string, optional): UUID of the new parent (null to move to root level)

**Response:**

```json
{
  "message": "Menu moved successfully"
}
```

**Error Responses:**

- `400 Bad Request`: Invalid UUID or validation error
- `404 Not Found`: Menu or new parent not found
- `500 Internal Server Error`: Circular reference or database error

**Notes:**

- Moving a menu will update its depth and the depth of all descendants
- Circular references are prevented
- The menu will be placed at the end of the new parent's children
- Order indices of old siblings will be adjusted

---

### 8. Reorder Menu (Bonus Feature)

**PATCH** `/api/menus/:id/reorder`

Reorder a menu item within the same parent level.

**Parameters:**

- `id` (path, required): UUID of the menu item to reorder

**Request Body:**

```json
{
  "new_order_index": 2
}
```

**Fields:**

- `new_order_index` (integer, required): New position (0-based index)

**Response:**

```json
{
  "message": "Menu reordered successfully"
}
```

**Error Responses:**

- `400 Bad Request`: Invalid UUID or order index
- `404 Not Found`: Menu not found
- `500 Internal Server Error`: Database error

**Notes:**

- Order index is 0-based (0 = first position)
- Must be within valid range (0 to number of siblings - 1)
- Other siblings will be automatically adjusted

---

## Data Models

### Menu Model

```typescript
{
  id: string (UUID)
  name: string (1-255 characters)
  parent_id: string | null (UUID)
  depth: integer (0 for root level)
  order_index: integer (position within siblings)
  created_at: string (ISO 8601 datetime)
  updated_at: string (ISO 8601 datetime)
  children?: Menu[] (only in tree structure)
}
```

---

## Status Codes

| Code | Description                                     |
| ---- | ----------------------------------------------- |
| 200  | OK - Request successful                         |
| 201  | Created - Resource created successfully         |
| 400  | Bad Request - Invalid input or validation error |
| 404  | Not Found - Resource not found                  |
| 500  | Internal Server Error - Server error            |

---

## Examples

### Example 1: Create a Menu Hierarchy

```bash
# 1. Create root menu
curl -X POST http://localhost:3000/api/menus \
  -H "Content-Type: application/json" \
  -d '{"name": "System Management"}'

# Response: { "data": { "id": "abc-123", ... } }

# 2. Create child menu
curl -X POST http://localhost:3000/api/menus \
  -H "Content-Type: application/json" \
  -d '{"name": "User Management", "parent_id": "abc-123"}'

# 3. Create sub-child menu
curl -X POST http://localhost:3000/api/menus \
  -H "Content-Type: application/json" \
  -d '{"name": "User List", "parent_id": "def-456"}'
```

### Example 2: Move Menu to Different Parent

```bash
# Move "User List" to root level
curl -X PATCH http://localhost:3000/api/menus/ghi-789/move \
  -H "Content-Type: application/json" \
  -d '{"new_parent_id": null}'
```

### Example 3: Reorder Menu Items

```bash
# Move menu to first position
curl -X PATCH http://localhost:3000/api/menus/ghi-789/reorder \
  -H "Content-Type: application/json" \
  -d '{"new_order_index": 0}'
```

---

## Validation Rules

### Menu Name

- Required
- Minimum length: 1 character
- Maximum length: 255 characters

### Parent ID

- Optional
- Must be a valid UUID format
- Parent must exist in database
- Cannot create circular references

### Order Index

- Must be >= 0
- Must be within valid range of siblings

---

## Business Rules

1. **Depth Calculation**: Automatically calculated based on parent

   - Root level: depth = 0
   - Child level: depth = parent.depth + 1

2. **Order Index**: Automatically assigned when creating

   - New items are placed at the end of their level
   - Can be changed using reorder endpoint

3. **Cascade Delete**: Deleting a menu deletes all descendants

4. **Circular Reference Prevention**: Cannot set a menu as its own parent or descendant

5. **Depth Update**: Moving a menu updates depth for the menu and all descendants

---

## Error Handling

All errors follow a consistent format:

```json
{
  "error": "Error Type",
  "message": "Human-readable error message",
  "details": "Additional technical details (optional)"
}
```

### Common Errors

**Invalid UUID:**

```json
{
  "error": "Bad Request",
  "message": "Invalid menu ID format"
}
```

**Menu Not Found:**

```json
{
  "error": "Not Found",
  "message": "menu not found"
}
```

**Validation Error:**

```json
{
  "error": "Validation Error",
  "message": "Invalid input data",
  "details": "Key: 'CreateMenuRequest.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

**Circular Reference:**

```json
{
  "error": "Internal Server Error",
  "message": "cannot move menu to its own descendant"
}
```

---

## Rate Limiting

Currently, there is no rate limiting implemented. For production use, consider implementing:

- Rate limiting per IP address
- Rate limiting per user (if authentication is added)
- Suggested limit: 100 requests per minute

---

## Versioning

Current API version: v1

The API version is not included in the URL path. Future versions may use:

- URL versioning: `/api/v2/menus`
- Header versioning: `Accept: application/vnd.api.v2+json`

---

## CORS

CORS is enabled for all origins (`*`). For production, configure specific allowed origins in the middleware.

---

## Pagination

Currently, all menus are returned in a single response. For large datasets, consider implementing:

- Pagination: `?page=1&limit=50`
- Filtering: `?parent_id=abc-123`
- Sorting: `?sort=name&order=asc`

---

## Performance Considerations

1. **Tree Structure**: Building the tree structure is done in-memory. For very large datasets, consider:

   - Caching the tree structure
   - Implementing lazy loading for children
   - Adding pagination

2. **Recursive Queries**: Depth updates use recursive queries. For deep hierarchies, this may be slow.

3. **Indexing**: Ensure database indexes on:
   - `id` (primary key)
   - `parent_id` (foreign key)
   - `order_index`
   - `deleted_at` (for soft deletes)

---

## Security Recommendations

1. **Authentication**: Implement JWT or OAuth2
2. **Authorization**: Add role-based access control
3. **Input Validation**: Already implemented with validator
4. **SQL Injection**: Protected by GORM's parameterized queries
5. **XSS**: Sanitize input if rendering in HTML
6. **CSRF**: Implement CSRF tokens for web applications
7. **Rate Limiting**: Prevent abuse
8. **HTTPS**: Use HTTPS in production

---

## Swagger Documentation

Interactive API documentation is available at:

```
http://localhost:3000/swagger/
```

The Swagger UI provides:

- Interactive API testing
- Request/response examples
- Schema definitions
- Try-it-out functionality
