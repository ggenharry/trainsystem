package models

import (
	"time"

	"gorm.io/gorm"
)

// ActivityParticipant 活动参与者模型
type ActivityParticipant struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	TeachingID   uint           `json:"teaching_id"`                            // 教学活动ID
	UserID       uint           `json:"user_id"`                                // 用户ID
	ResidentID   uint           `json:"resident_id"`                            // 规培生ID
	DepartmentID uint           `json:"department_id"`                          // 部门ID
	Status       string         `gorm:"size:20;default:'joined'" json:"status"` // 参与状态：joined, completed, absent
	Score        float64        `json:"score"`                                  // 活动评分
	Feedback     string         `gorm:"type:text" json:"feedback"`              // 反馈意见
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	TeachingActivity TeachingActivity `gorm:"foreignKey:TeachingID" json:"teaching_activity"`
	User             User             `gorm:"foreignKey:UserID" json:"user"`
	Resident         User             `gorm:"foreignKey:ResidentID" json:"resident"`
	Department       Department       `gorm:"foreignKey:DepartmentID" json:"department"`
}

// TableName 指定表名
func (ActivityParticipant) TableName() string {
	return "activity_participants"
}

// BeforeCreate 创建前的钩子函数
func (ap *ActivityParticipant) BeforeCreate(tx *gorm.DB) error {
	// 确保状态字段默认为"joined"
	if ap.Status == "" {
		ap.Status = "joined"
	}
	// 可以在这里添加其他创建前的验证或处理逻辑
	return nil
}
