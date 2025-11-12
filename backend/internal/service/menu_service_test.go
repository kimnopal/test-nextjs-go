package service

import (
	"errors"
	"menu-management-api/internal/dto"
	"menu-management-api/internal/models"
	"testing"

	"github.com/google/uuid"
)

// Mock repository for testing
type mockMenuRepository struct {
	menus       map[uuid.UUID]*models.Menu
	maxOrderIdx int
}

func newMockMenuRepository() *mockMenuRepository {
	return &mockMenuRepository{
		menus:       make(map[uuid.UUID]*models.Menu),
		maxOrderIdx: -1,
	}
}

func (m *mockMenuRepository) Create(menu *models.Menu) error {
	if menu.ID == uuid.Nil {
		menu.ID = uuid.New()
	}
	m.menus[menu.ID] = menu
	return nil
}

func (m *mockMenuRepository) FindByID(id uuid.UUID) (*models.Menu, error) {
	menu, exists := m.menus[id]
	if !exists {
		return nil, errors.New("menu not found")
	}
	return menu, nil
}

func (m *mockMenuRepository) FindAll() ([]models.Menu, error) {
	var result []models.Menu
	for _, menu := range m.menus {
		result = append(result, *menu)
	}
	return result, nil
}

func (m *mockMenuRepository) Update(menu *models.Menu) error {
	if _, exists := m.menus[menu.ID]; !exists {
		return errors.New("menu not found")
	}
	m.menus[menu.ID] = menu
	return nil
}

func (m *mockMenuRepository) Delete(id uuid.UUID) error {
	if _, exists := m.menus[id]; !exists {
		return errors.New("menu not found")
	}
	delete(m.menus, id)
	return nil
}

func (m *mockMenuRepository) FindChildren(parentID uuid.UUID) ([]models.Menu, error) {
	var children []models.Menu
	for _, menu := range m.menus {
		if menu.ParentID != nil && *menu.ParentID == parentID {
			children = append(children, *menu)
		}
	}
	return children, nil
}

func (m *mockMenuRepository) FindByParentID(parentID *uuid.UUID) ([]models.Menu, error) {
	var result []models.Menu
	for _, menu := range m.menus {
		if parentID == nil && menu.ParentID == nil {
			result = append(result, *menu)
		} else if parentID != nil && menu.ParentID != nil && *menu.ParentID == *parentID {
			result = append(result, *menu)
		}
	}
	return result, nil
}

func (m *mockMenuRepository) GetMaxOrderIndex(parentID *uuid.UUID) (int, error) {
	return m.maxOrderIdx, nil
}

func (m *mockMenuRepository) UpdateOrderIndex(id uuid.UUID, orderIndex int) error {
	menu, exists := m.menus[id]
	if !exists {
		return errors.New("menu not found")
	}
	menu.OrderIndex = orderIndex
	return nil
}

func (m *mockMenuRepository) UpdateParentAndDepth(id uuid.UUID, parentID *uuid.UUID, depth int) error {
	menu, exists := m.menus[id]
	if !exists {
		return errors.New("menu not found")
	}
	menu.ParentID = parentID
	menu.Depth = depth
	return nil
}

func (m *mockMenuRepository) ReorderSiblings(parentID *uuid.UUID, startIndex int) error {
	return nil
}

func (m *mockMenuRepository) GetDescendants(id uuid.UUID) ([]models.Menu, error) {
	return []models.Menu{}, nil
}

// Tests
func TestCreateMenu_Success(t *testing.T) {
	repo := newMockMenuRepository()
	service := NewMenuService(repo)

	req := &dto.CreateMenuRequest{
		Name:     "Test Menu",
		ParentID: nil,
	}

	menu, err := service.CreateMenu(req)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if menu.Name != "Test Menu" {
		t.Errorf("Expected name 'Test Menu', got '%s'", menu.Name)
	}

	if menu.Depth != 0 {
		t.Errorf("Expected depth 0, got %d", menu.Depth)
	}
}

func TestCreateMenu_WithParent(t *testing.T) {
	repo := newMockMenuRepository()
	service := NewMenuService(repo)

	// Create parent menu
	parentReq := &dto.CreateMenuRequest{
		Name:     "Parent Menu",
		ParentID: nil,
	}
	parent, _ := service.CreateMenu(parentReq)

	// Create child menu
	childReq := &dto.CreateMenuRequest{
		Name:     "Child Menu",
		ParentID: &parent.ID,
	}

	child, err := service.CreateMenu(childReq)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if child.Depth != 1 {
		t.Errorf("Expected depth 1, got %d", child.Depth)
	}

	if child.ParentID == nil || *child.ParentID != parent.ID {
		t.Errorf("Expected parent ID %s, got %v", parent.ID, child.ParentID)
	}
}

func TestGetMenuByID_Success(t *testing.T) {
	repo := newMockMenuRepository()
	service := NewMenuService(repo)

	// Create a menu
	req := &dto.CreateMenuRequest{
		Name:     "Test Menu",
		ParentID: nil,
	}
	created, _ := service.CreateMenu(req)

	// Get the menu
	menu, err := service.GetMenuByID(created.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if menu.ID != created.ID {
		t.Errorf("Expected ID %s, got %s", created.ID, menu.ID)
	}
}

func TestGetMenuByID_NotFound(t *testing.T) {
	repo := newMockMenuRepository()
	service := NewMenuService(repo)

	randomID := uuid.New()
	_, err := service.GetMenuByID(randomID)
	if err == nil {
		t.Error("Expected error for non-existent menu, got nil")
	}
}

func TestDeleteMenu_Success(t *testing.T) {
	repo := newMockMenuRepository()
	service := NewMenuService(repo)

	// Create a menu
	req := &dto.CreateMenuRequest{
		Name:     "Test Menu",
		ParentID: nil,
	}
	created, _ := service.CreateMenu(req)

	// Delete the menu
	err := service.DeleteMenu(created.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Verify it's deleted
	_, err = service.GetMenuByID(created.ID)
	if err == nil {
		t.Error("Expected error for deleted menu, got nil")
	}
}

