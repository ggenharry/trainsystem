package models

import (
	"time"

	"gorm.io/gorm"
)

// TaskActivity 任务活动模型
type TaskActivity struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	TaskID      uint           `json:"task_id"`
	ResidentID  uint           `json:"resident_id"`
	Status      string         `gorm:"size:20;default:'pending'" json:"status"`
	Progress    float64        `gorm:"default:0" json:"progress"`
	CompletedAt time.Time      `json:"completed_at,omitempty"`
	Notes       string         `gorm:"size:500" json:"notes,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Task     Task `gorm:"foreignKey:TaskID" json:"task"`
	Resident User `gorm:"foreignKey:ResidentID" json:"resident"`
}

// DepartmentTask 科室任务模型
type DepartmentTask struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	DepartmentID  uint           `json:"department_id"`
	TaskType      string         `gorm:"size:50;not null" json:"task_type"`
	Name          string         `gorm:"size:100;not null" json:"name"`
	TimesRequired int            `json:"times_required"` // 次数要求
	Description   string         `gorm:"size:200" json:"description"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`
}

// TeachingActivity 教学活动模型
type TeachingActivity struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	DepartmentID      uint           `json:"department_id"`
	Name              string         `gorm:"size:100;not null" json:"name"`
	ActivityType      string         `gorm:"size:50;not null" json:"activity_type"`
	StartTime         time.Time      `json:"start_time"`
	EndTime           time.Time      `json:"end_time"`
	Location          string         `gorm:"size:100" json:"location"`
	ResponsiblePerson string         `gorm:"size:50" json:"responsible_person"`
	Description       string         `gorm:"size:200" json:"description"`
	Status            string         `gorm:"size:20;default:'planned'" json:"status"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`
}

// TeachingActivityParticipation 教学活动参与记录模型
type TeachingActivityParticipation struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	TeachingActivityID uint           `json:"teaching_activity_id"`
	UserID             uint           `json:"user_id"`
	Status             string         `gorm:"size:20;default:'registered'" json:"status"`
	SignInTime         *time.Time     `json:"sign_in_time"`
	EvaluationScore    float64        `json:"evaluation_score"`
	EvaluationContent  string         `gorm:"size:500" json:"evaluation_content"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	TeachingActivity TeachingActivity `gorm:"foreignKey:TeachingActivityID" json:"teaching_activity"`
	User             User             `gorm:"foreignKey:UserID" json:"user"`
}
