package models

import "time"

type Category struct {
	ID            int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name          string     `json:"name" gorm:"size:255;not null"`
	Slug          string     `json:"slug" gorm:"size:255;unique;not null"`
	ParentID      *uint      `json:"parent_id" gorm:"index"` // Pode ser nulo para categorias de nível superior
	Parent        *Category  `json:"parent,omitempty" gorm:"foreignKey:ParentID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Subcategories []Category `json:"subcategories,omitempty" gorm:"foreignKey:ParentID"`
	CreatedAt     time.Time  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
}
