package models

import (
	"time"

	"gorm.io/gorm"
)

// ResidentFile 规培档案模型
type ResidentFile struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `json:"user_id"`
	ResidentID  uint           `json:"resident_id"` // 规培生ID
	FileName    string         `gorm:"size:255;not null" json:"file_name"`
	FilePath    string         `gorm:"size:500;not null" json:"file_path"`
	FileType    string         `gorm:"size:50" json:"file_type"`
	FileSize    int64          `json:"file_size"`
	Description string         `gorm:"size:500" json:"description"`
	UploadDate  time.Time      `json:"upload_date"`
	UploadedBy  uint           `json:"uploaded_by"` // 上传者ID
	StartTime   time.Time      `json:"start_time"`
	EndTime     time.Time      `json:"end_time"`
	Status      string         `gorm:"size:20;default:'in_progress'" json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User     User                 `gorm:"foreignKey:UserID" json:"user"`
	Resident User                 `gorm:"foreignKey:ResidentID" json:"resident"` // 关联规培生
	Uploader User                 `gorm:"foreignKey:UploadedBy" json:"uploader"` // 关联上传者
	Records  []ResidentFileRecord `gorm:"foreignKey:FileID" json:"records"`
}

// ResidentFileRecord 规培档案记录模型
type ResidentFileRecord struct {
	ID                            uint           `gorm:"primaryKey" json:"id"`
	FileID                        uint           `json:"file_id"`
	RotationRecordID              uint           `json:"rotation_record_id"`
	DepartmentTaskCompletion      string         `gorm:"size:200" json:"department_task_completion"`
	TeachingActivityParticipation string         `gorm:"size:200" json:"teaching_activity_participation"`
	EvaluationFormID              uint           `json:"evaluation_form_id"`
	CreatedAt                     time.Time      `json:"created_at"`
	UpdatedAt                     time.Time      `json:"updated_at"`
	DeletedAt                     gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	File           ResidentFile   `gorm:"foreignKey:FileID" json:"file"`
	RotationRecord RotationRecord `gorm:"foreignKey:RotationRecordID" json:"rotation_record"`
	EvaluationForm EvaluationForm `gorm:"foreignKey:EvaluationFormID" json:"evaluation_form"`
}
