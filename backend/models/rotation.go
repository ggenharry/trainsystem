package models

import (
	"time"

	"gorm.io/gorm"
)

// RotationTemplate 轮转计划模板模型
type RotationTemplate struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	SpecialtyBaseID uint           `json:"specialty_base_id"`
	DepartmentID    uint           `json:"department_id"`
	RotationTime    int            `gorm:"not null" json:"rotation_time"`   // 轮转时间（月）
	IsRequired      bool           `gorm:"default:true" json:"is_required"` // 是否必轮
	Capacity        int            `json:"capacity"`                        // 容纳人数
	Description     string         `gorm:"size:200" json:"description"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	SpecialtyBase SpecialtyBase `gorm:"foreignKey:SpecialtyBaseID" json:"specialty_base"`
	Department    Department    `gorm:"foreignKey:DepartmentID" json:"department"`
}

// RotationPlan 轮转计划模型
type RotationPlan struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	UserID          uint           `json:"user_id"`
	ResidentID      uint           `json:"resident_id"`                                 // 规培生ID
	ResidentName    string         `gorm:"size:50" json:"resident_name"`                // 规培生姓名
	StartDate       time.Time      `json:"start_date"`                                  // 开始日期
	EndDate         time.Time      `json:"end_date"`                                    // 结束日期
	RotationCycle   int            `json:"rotation_cycle"`                              // 轮转周期
	PlanDescription string         `gorm:"size:200" json:"plan_description"`            // 计划描述
	PlanStatus      string         `gorm:"size:20;default:'active'" json:"plan_status"` // 计划状态
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User              User               `gorm:"foreignKey:UserID" json:"user"`
	Resident          User               `gorm:"foreignKey:ResidentID" json:"resident"`
	RotationSchedules []RotationSchedule `gorm:"foreignKey:RotationPlanID" json:"rotation_schedules"`
}

type Rotation struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	RotationPlanID uint           `json:"rotation_plan_id"`
	ResidentID     uint           `json:"resident_id"` // 规培生ID
	DepartmentID   uint           `json:"department_id"`
	StartDate      time.Time      `json:"start_date"`
	EndDate        time.Time      `json:"end_date"`
	Status         string         `gorm:"size:20;default:'scheduled'" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Resident     User         `gorm:"foreignKey:ResidentID" json:"resident"`
	RotationPlan RotationPlan `gorm:"foreignKey:RotationPlanID" json:"rotation_plan"`
	Department   Department   `gorm:"foreignKey:DepartmentID" json:"department"`
}

// RotationSchedule 轮转表模型
type RotationSchedule struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	RotationPlanID    uint           `json:"rotation_plan_id"`
	RotationID        uint           `json:"rotation_id"`
	DepartmentID      uint           `json:"department_id"`
	DepartmentName    string         `gorm:"size:50" json:"department_name"`                   // 部门名称
	ScheduleStartDate time.Time      `json:"schedule_start_date"`                              // 计划开始日期
	ScheduleEndDate   time.Time      `json:"schedule_end_date"`                                // 计划结束日期
	PreceptorID       uint           `json:"preceptor_id"`                                     // 带教老师ID
	PreceptorName     string         `gorm:"size:50" json:"preceptor_name"`                    // 带教老师姓名
	ScheduleStatus    string         `gorm:"size:20;default:'pending'" json:"schedule_status"` // 计划状态
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	RotationPlan   RotationPlan   `gorm:"foreignKey:RotationPlanID" json:"rotation_plan"`
	Rotation       Rotation       `gorm:"foreignKey:RotationID" json:"rotation"`
	Department     Department     `gorm:"foreignKey:DepartmentID" json:"department"`
	Preceptor      User           `gorm:"foreignKey:PreceptorID" json:"preceptor"` // 带教老师
	RotationRecord RotationRecord `gorm:"foreignKey:RotationScheduleID" json:"rotation_record"`
}

// RotationRecord 轮转记录模型
type RotationRecord struct {
	ID                 uint           `gorm:"primaryKey" json:"id"`
	RotationScheduleID uint           `json:"rotation_schedule_id"`
	UserID             uint           `json:"user_id"`
	DepartmentID       uint           `json:"department_id"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	RotationSchedule *RotationSchedule `gorm:"foreignKey:RotationScheduleID" json:"rotation_schedule"`
	User             User              `gorm:"foreignKey:UserID" json:"user"`
	Department       Department        `gorm:"foreignKey:DepartmentID" json:"department"`
}
