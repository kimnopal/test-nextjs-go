package service

import (
	"errors"
	"fmt"
	"menu-management-api/internal/dto"
	"menu-management-api/internal/models"
	"menu-management-api/internal/repository"

	"github.com/google/uuid"
)

type MenuService interface {
	CreateMenu(req *dto.CreateMenuRequest) (*models.Menu, error)
	GetMenuByID(id uuid.UUID) (*models.Menu, error)
	GetAllMenus() ([]dto.MenuResponse, error)
	UpdateMenu(id uuid.UUID, req *dto.UpdateMenuRequest) (*models.Menu, error)
	DeleteMenu(id uuid.UUID) error
	MoveMenu(id uuid.UUID, req *dto.MoveMenuRequest) error
	ReorderMenu(id uuid.UUID, req *dto.ReorderMenuRequest) error
}

type menuService struct {
	repo repository.MenuRepository
}

func NewMenuService(repo repository.MenuRepository) MenuService {
	return &menuService{repo: repo}
}

func (s *menuService) CreateMenu(req *dto.CreateMenuRequest) (*models.Menu, error) {
	// Calculate depth
	depth := 0
	if req.ParentID != nil {
		parent, err := s.repo.FindByID(*req.ParentID)
		if err != nil {
			return nil, errors.New("parent menu not found")
		}
		depth = parent.Depth + 1
	}

	// Get the next order index
	maxOrder, err := s.repo.GetMaxOrderIndex(req.ParentID)
	if err != nil {
		return nil, err
	}

	menu := &models.Menu{
		Name:       req.Name,
		ParentID:   req.ParentID,
		Depth:      depth,
		OrderIndex: maxOrder + 1,
	}

	if err := s.repo.Create(menu); err != nil {
		return nil, err
	}

	return menu, nil
}

func (s *menuService) GetMenuByID(id uuid.UUID) (*models.Menu, error) {
	return s.repo.FindByID(id)
}

func (s *menuService) GetAllMenus() ([]dto.MenuResponse, error) {
	menus, err := s.repo.FindAll()
	if err != nil {
		return nil, err
	}

	// Build tree structure
	return s.buildTree(menus, nil), nil
}

func (s *menuService) buildTree(menus []models.Menu, parentID *uuid.UUID) []dto.MenuResponse {
	var result []dto.MenuResponse

	for _, menu := range menus {
		// Check if this menu belongs to the current parent
		if (parentID == nil && menu.ParentID == nil) ||
			(parentID != nil && menu.ParentID != nil && *menu.ParentID == *parentID) {
			
			response := dto.MenuResponse{
				ID:         menu.ID,
				Name:       menu.Name,
				ParentID:   menu.ParentID,
				Depth:      menu.Depth,
				OrderIndex: menu.OrderIndex,
				CreatedAt:  menu.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
				UpdatedAt:  menu.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
			}

			// Recursively build children
			children := s.buildTree(menus, &menu.ID)
			if len(children) > 0 {
				response.Children = children
			}

			result = append(result, response)
		}
	}

	return result
}

func (s *menuService) UpdateMenu(id uuid.UUID, req *dto.UpdateMenuRequest) (*models.Menu, error) {
	menu, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Check if parent is being changed
	parentChanged := false
	if req.ParentID != menu.ParentID {
		if req.ParentID != nil && menu.ParentID != nil && *req.ParentID != *menu.ParentID {
			parentChanged = true
		} else if (req.ParentID == nil && menu.ParentID != nil) || (req.ParentID != nil && menu.ParentID == nil) {
			parentChanged = true
		}
	}

	// Validate parent change
	if parentChanged {
		// Check if new parent exists
		if req.ParentID != nil {
			_, err := s.repo.FindByID(*req.ParentID)
			if err != nil {
				return nil, errors.New("parent menu not found")
			}

			// Check for circular reference
			if err := s.validateNoCircularReference(id, *req.ParentID); err != nil {
				return nil, err
			}
		}

		// Update depth for this menu and all descendants
		newDepth := 0
		if req.ParentID != nil {
			parent, _ := s.repo.FindByID(*req.ParentID)
			newDepth = parent.Depth + 1
		}

		if err := s.updateDepthRecursively(id, newDepth); err != nil {
			return nil, err
		}
	}

	menu.Name = req.Name
	menu.ParentID = req.ParentID

	if err := s.repo.Update(menu); err != nil {
		return nil, err
	}

	return menu, nil
}

func (s *menuService) DeleteMenu(id uuid.UUID) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	return s.repo.Delete(id)
}

func (s *menuService) MoveMenu(id uuid.UUID, req *dto.MoveMenuRequest) error {
	menu, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Check if parent is actually changing
	if req.NewParentID == menu.ParentID {
		return errors.New("menu is already under this parent")
	}

	if req.NewParentID != nil && menu.ParentID != nil && *req.NewParentID == *menu.ParentID {
		return errors.New("menu is already under this parent")
	}

	// Validate new parent exists
	newDepth := 0
	if req.NewParentID != nil {
		parent, err := s.repo.FindByID(*req.NewParentID)
		if err != nil {
			return errors.New("new parent menu not found")
		}
		newDepth = parent.Depth + 1

		// Check for circular reference
		if err := s.validateNoCircularReference(id, *req.NewParentID); err != nil {
			return err
		}
	}

	// Get the next order index in the new parent
	maxOrder, err := s.repo.GetMaxOrderIndex(req.NewParentID)
	if err != nil {
		return err
	}

	// Update order indices of old siblings
	if err := s.repo.ReorderSiblings(menu.ParentID, menu.OrderIndex); err != nil {
		return err
	}

	// Update the menu
	menu.ParentID = req.NewParentID
	menu.OrderIndex = maxOrder + 1

	// Update depth for this menu and all descendants
	if err := s.updateDepthRecursively(id, newDepth); err != nil {
		return err
	}

	return s.repo.Update(menu)
}

func (s *menuService) ReorderMenu(id uuid.UUID, req *dto.ReorderMenuRequest) error {
	menu, err := s.repo.FindByID(id)
	if err != nil {
		return err
	}

	// Get all siblings
	siblings, err := s.repo.FindByParentID(menu.ParentID)
	if err != nil {
		return err
	}

	// Validate new order index
	if req.NewOrderIndex < 0 || req.NewOrderIndex >= len(siblings) {
		return fmt.Errorf("invalid order index: must be between 0 and %d", len(siblings)-1)
	}

	oldIndex := menu.OrderIndex
	newIndex := req.NewOrderIndex

	if oldIndex == newIndex {
		return errors.New("menu is already at this position")
	}

	// Reorder siblings
	if oldIndex < newIndex {
		// Moving down: shift items between old and new position up
		for i := range siblings {
			if siblings[i].OrderIndex > oldIndex && siblings[i].OrderIndex <= newIndex {
				if err := s.repo.UpdateOrderIndex(siblings[i].ID, siblings[i].OrderIndex-1); err != nil {
					return err
				}
			}
		}
	} else {
		// Moving up: shift items between new and old position down
		for i := range siblings {
			if siblings[i].OrderIndex >= newIndex && siblings[i].OrderIndex < oldIndex {
				if err := s.repo.UpdateOrderIndex(siblings[i].ID, siblings[i].OrderIndex+1); err != nil {
					return err
				}
			}
		}
	}

	// Update the menu's order index
	return s.repo.UpdateOrderIndex(id, newIndex)
}

func (s *menuService) validateNoCircularReference(menuID, newParentID uuid.UUID) error {
	// Check if the new parent is the menu itself
	if menuID == newParentID {
		return errors.New("cannot set menu as its own parent")
	}

	// Check if the new parent is a descendant of the menu
	descendants, err := s.repo.GetDescendants(menuID)
	if err != nil {
		return err
	}

	for _, desc := range descendants {
		if desc.ID == newParentID {
			return errors.New("cannot move menu to its own descendant")
		}
	}

	return nil
}

func (s *menuService) updateDepthRecursively(menuID uuid.UUID, newDepth int) error {
	// Update the menu's depth
	menu, err := s.repo.FindByID(menuID)
	if err != nil {
		return err
	}

	if err := s.repo.UpdateParentAndDepth(menuID, menu.ParentID, newDepth); err != nil {
		return err
	}

	// Update all descendants
	descendants, err := s.repo.GetDescendants(menuID)
	if err != nil {
		return err
	}

	depthDiff := newDepth - menu.Depth
	for _, desc := range descendants {
		newDescDepth := desc.Depth + depthDiff
		if err := s.repo.UpdateParentAndDepth(desc.ID, desc.ParentID, newDescDepth); err != nil {
			return err
		}
	}

	return nil
}

