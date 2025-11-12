package dto

import (
	"github.com/google/uuid"
)

// CreateMenuRequest represents the request body for creating a menu
type CreateMenuRequest struct {
	Name     string     `json:"name" validate:"required,min=1,max=255"`
	ParentID *uuid.UUID `json:"parent_id" validate:"omitempty,uuid"`
}

// UpdateMenuRequest represents the request body for updating a menu
type UpdateMenuRequest struct {
	Name     string     `json:"name" validate:"required,min=1,max=255"`
	ParentID *uuid.UUID `json:"parent_id" validate:"omitempty,uuid"`
}

// MoveMenuRequest represents the request body for moving a menu to a different parent
type MoveMenuRequest struct {
	NewParentID *uuid.UUID `json:"new_parent_id" validate:"omitempty,uuid"`
}

// ReorderMenuRequest represents the request body for reordering a menu
type ReorderMenuRequest struct {
	NewOrderIndex int `json:"new_order_index" validate:"required,min=0"`
}

// MenuResponse represents the response for a single menu item
type MenuResponse struct {
	ID         uuid.UUID       `json:"id"`
	Name       string          `json:"name"`
	ParentID   *uuid.UUID      `json:"parent_id"`
	Depth      int             `json:"depth"`
	OrderIndex int             `json:"order_index"`
	Children   []MenuResponse  `json:"children,omitempty"`
	CreatedAt  string          `json:"created_at"`
	UpdatedAt  string          `json:"updated_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string      `json:"error"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

