package kgorm

import (
	"time"

	"gorm.io/gorm"
)

type KMA_MODEL struct {
	ID        uint `gorm:"primarykey" json:"ID"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
