package repository

import (
	"errors"
	"menu-management-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type MenuRepository interface {
	Create(menu *models.Menu) error
	FindByID(id uuid.UUID) (*models.Menu, error)
	FindAll() ([]models.Menu, error)
	Update(menu *models.Menu) error
	Delete(id uuid.UUID) error
	FindChildren(parentID uuid.UUID) ([]models.Menu, error)
	FindByParentID(parentID *uuid.UUID) ([]models.Menu, error)
	GetMaxOrderIndex(parentID *uuid.UUID) (int, error)
	UpdateOrderIndex(id uuid.UUID, orderIndex int) error
	UpdateParentAndDepth(id uuid.UUID, parentID *uuid.UUID, depth int) error
	ReorderSiblings(parentID *uuid.UUID, startIndex int) error
	GetDescendants(id uuid.UUID) ([]models.Menu, error)
}

type menuRepository struct {
	db *gorm.DB
}

func NewMenuRepository(db *gorm.DB) MenuRepository {
	return &menuRepository{db: db}
}

func (r *menuRepository) Create(menu *models.Menu) error {
	return r.db.Create(menu).Error
}

func (r *menuRepository) FindByID(id uuid.UUID) (*models.Menu, error) {
	var menu models.Menu
	err := r.db.Where("id = ?", id).First(&menu).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("menu not found")
		}
		return nil, err
	}
	return &menu, nil
}

func (r *menuRepository) FindAll() ([]models.Menu, error) {
	var menus []models.Menu
	err := r.db.Order("order_index ASC").Find(&menus).Error
	return menus, err
}

func (r *menuRepository) Update(menu *models.Menu) error {
	return r.db.Save(menu).Error
}

func (r *menuRepository) Delete(id uuid.UUID) error {
	// GORM will handle cascade delete due to the foreign key constraint
	return r.db.Delete(&models.Menu{}, "id = ?", id).Error
}

func (r *menuRepository) FindChildren(parentID uuid.UUID) ([]models.Menu, error) {
	var children []models.Menu
	err := r.db.Where("parent_id = ?", parentID).Order("order_index ASC").Find(&children).Error
	return children, err
}

func (r *menuRepository) FindByParentID(parentID *uuid.UUID) ([]models.Menu, error) {
	var menus []models.Menu
	query := r.db.Order("order_index ASC")
	
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	
	err := query.Find(&menus).Error
	return menus, err
}

func (r *menuRepository) GetMaxOrderIndex(parentID *uuid.UUID) (int, error) {
	var maxOrder int
	query := r.db.Model(&models.Menu{})
	
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	
	err := query.Select("COALESCE(MAX(order_index), -1)").Scan(&maxOrder).Error
	return maxOrder, err
}

func (r *menuRepository) UpdateOrderIndex(id uuid.UUID, orderIndex int) error {
	return r.db.Model(&models.Menu{}).Where("id = ?", id).Update("order_index", orderIndex).Error
}

func (r *menuRepository) UpdateParentAndDepth(id uuid.UUID, parentID *uuid.UUID, depth int) error {
	updates := map[string]interface{}{
		"parent_id": parentID,
		"depth":     depth,
	}
	return r.db.Model(&models.Menu{}).Where("id = ?", id).Updates(updates).Error
}

func (r *menuRepository) ReorderSiblings(parentID *uuid.UUID, startIndex int) error {
	query := r.db.Model(&models.Menu{}).Where("order_index > ?", startIndex)
	
	if parentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *parentID)
	}
	
	return query.Update("order_index", gorm.Expr("order_index - 1")).Error
}

func (r *menuRepository) GetDescendants(id uuid.UUID) ([]models.Menu, error) {
	var descendants []models.Menu
	
	// Using recursive CTE to get all descendants
	query := `
		WITH RECURSIVE menu_tree AS (
			SELECT id, name, parent_id, depth, order_index, created_at, updated_at
			FROM menus
			WHERE parent_id = ? AND deleted_at IS NULL
			
			UNION ALL
			
			SELECT m.id, m.name, m.parent_id, m.depth, m.order_index, m.created_at, m.updated_at
			FROM menus m
			INNER JOIN menu_tree mt ON m.parent_id = mt.id
			WHERE m.deleted_at IS NULL
		)
		SELECT * FROM menu_tree
	`
	
	err := r.db.Raw(query, id).Scan(&descendants).Error
	return descendants, err
}

