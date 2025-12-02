package models

import (
	"time"

	"gorm.io/gorm"
)

// Task 任务模型
type Task struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:100;not null" json:"name"`
	DepartmentID uint           `json:"department_id,omitempty"`
	SpecialtyID  uint           `json:"specialty_id,omitempty"`
	Type         string         `gorm:"size:50;not null" json:"type"`
	Description  string         `gorm:"size:500" json:"description,omitempty"`
	IsRequired   bool           `gorm:"default:true" json:"is_required"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Department Department `gorm:"foreignKey:DepartmentID" json:"department,omitempty"`
	TaskActivities []TaskActivity `gorm:"foreignKey:TaskID" json:"task_activities,omitempty"`
}