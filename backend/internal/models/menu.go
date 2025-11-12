package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Menu represents a menu item in the hierarchical structure
type Menu struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey" json:"id"`
	Name       string     `gorm:"type:varchar(255);not null" json:"name"`
	ParentID   *uuid.UUID `gorm:"type:uuid;index" json:"parent_id"`
	Parent     *Menu      `gorm:"foreignKey:ParentID;constraint:OnDelete:CASCADE" json:"parent,omitempty"`
	Children   []Menu     `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Depth      int        `gorm:"not null;default:0" json:"depth"`
	OrderIndex int        `gorm:"not null;default:0;index" json:"order_index"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate hook to generate UUID
func (m *Menu) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

// TableName specifies the table name for Menu model
func (Menu) TableName() string {
	return "menus"
}

