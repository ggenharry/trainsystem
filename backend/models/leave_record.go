package models

import (
	"time"

	"gorm.io/gorm"
)

// LeaveRecord 休假记录模型
type LeaveRecord struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	ResidentID       uint           `json:"resident_id"`                             // 住院医师ID
	DepartmentID     uint           `json:"department_id"`                           // 科室ID
	LeaveType        string         `gorm:"size:50;not null" json:"leave_type"`      // 休假类型：年假、病假、事假、婚假、产假等
	StartDate        time.Time      `json:"start_date"`                              // 开始日期
	EndDate          time.Time      `json:"end_date"`                                // 结束日期
	Duration         float64        `json:"duration"`                                // 休假时长（天）
	Reason           string         `gorm:"size:500" json:"reason"`                  // 休假原因
	Status           string         `gorm:"size:20;default:'pending'" json:"status"` // 状态：pending(待审批)、approved(已批准)、rejected(已拒绝)
	ApproverID       uint           `json:"approver_id"`                             // 审批人ID
	ApprovalTime     *time.Time     `json:"approval_time"`                           // 审批时间
	ApprovalComments string         `gorm:"size:500" json:"approval_comments"`       // 审批意见
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Resident   User       `gorm:"foreignKey:ResidentID" json:"resident"`
	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`
	Approver   User       `gorm:"foreignKey:ApproverID" json:"approver"`
}

// TableName 指定表名
func (LeaveRecord) TableName() string {
	return "leave_records"
}

// BeforeCreate 创建前的钩子函数
func (lr *LeaveRecord) BeforeCreate(tx *gorm.DB) error {
	// 计算休假时长
	if !lr.EndDate.IsZero() && !lr.StartDate.IsZero() {
		duration := lr.EndDate.Sub(lr.StartDate).Hours() / 24
		lr.Duration = duration + 1 // 包括开始日期和结束日期
	}
	return nil
}

// BeforeUpdate 更新前的钩子函数
func (lr *LeaveRecord) BeforeUpdate(tx *gorm.DB) error {
	// 当状态变更为已批准或已拒绝时，记录审批时间
	if tx.Statement.Changed("Status") {
		// 使用模型实例直接获取当前状态值
		status := lr.Status
		if status == "approved" || status == "rejected" {
			now := time.Now()
			lr.ApprovalTime = &now
		}
	}
	return nil
}
