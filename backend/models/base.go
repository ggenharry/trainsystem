package models

import (
	"time"

	"gorm.io/gorm"
)

// Base 规培基地模型
type Base struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Level       string         `gorm:"size:20;not null" json:"level"`
	Location    string         `gorm:"size:100;not null" json:"location"`
	Director    string         `gorm:"size:50;not null" json:"director"`
	Phone       string         `gorm:"size:20;not null" json:"phone"`
	Description string         `gorm:"size:200" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	SpecialtyBases []SpecialtyBase `gorm:"foreignKey:BaseID" json:"specialty_bases"`
}

// SpecialtyBase 专业基地模型
type SpecialtyBase struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	BaseID      uint           `json:"base_id"`
	Description string         `gorm:"size:200" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Base         Base         `gorm:"foreignKey:BaseID" json:"base"`
	Departments  []Department `gorm:"foreignKey:SpecialtyBaseID" json:"departments"`
}
