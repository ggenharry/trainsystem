package models

import (
	"time"

	"gorm.io/gorm"
)

// Department 医院实际科室模型
type Department struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Code            string         `gorm:"uniqueIndex;size:20;not null" json:"code"`
	SpecialtyBaseID uint           `json:"specialty_base_id"`
	Capacity        int            `json:"capacity"`
	Description     string         `gorm:"size:200" json:"description"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	SpecialtyBase SpecialtyBase `gorm:"foreignKey:SpecialtyBaseID" json:"specialty_base"`
}

// NationalDepartment 国家规范科室模型
type NationalDepartment struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Specialty   string         `gorm:"size:50;not null" json:"specialty"`
	Description string         `gorm:"size:200" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// DepartmentMapping 科室对照关系模型
type DepartmentMapping struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	NationalDepartmentID uint           `json:"national_department_id"`
	DepartmentID         uint           `json:"department_id"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	NationalDepartment NationalDepartment `gorm:"foreignKey:NationalDepartmentID" json:"national_department"`
	Department         Department         `gorm:"foreignKey:DepartmentID" json:"department"`
}
