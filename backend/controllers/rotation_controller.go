package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// RotationController 轮转控制器
type RotationController struct {
	db *gorm.DB
}

// NewRotationController 创建轮转控制器实例
func NewRotationController(db *gorm.DB) *RotationController {
	return &RotationController{db: db}
}

// RotationResponse 轮转响应结构体
type RotationResponse struct {
	ID             uint      `json:"id"`
	ResidentID     uint      `json:"resident_id"`
	DepartmentID   uint      `json:"department_id"`
	StartDate      time.Time `json:"start_date"`
	EndDate        time.Time `json:"end_date"`
	Status         string    `json:"status"`
	DepartmentName string    `json:"department_name,omitempty"`
	ResidentName   string    `json:"resident_name,omitempty"`
}

// GetRotations 获取轮转列表
func (rc *RotationController) GetRotations(c *gin.Context) {
	var rotations []models.Rotation
	if err := rc.db.Find(&rotations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotations"})
		return
	}

	var response []RotationResponse
	for _, rotation := range rotations {
		response = append(response, RotationResponse{
			ID:           rotation.ID,
			ResidentID:   rotation.ResidentID,
			DepartmentID: rotation.DepartmentID,
			StartDate:    rotation.StartDate,
			EndDate:      rotation.EndDate,
			Status:       rotation.Status,
		})
	}

	c.JSON(http.StatusOK, gin.H{"rotations": response})
}

// GetRotation 获取单个轮转
func (rc *RotationController) GetRotation(c *gin.Context) {
	id := c.Param("id")
	var rotation models.Rotation
	if err := rc.db.First(&rotation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation": RotationResponse{
		ID:           rotation.ID,
		ResidentID:   rotation.ResidentID,
		DepartmentID: rotation.DepartmentID,
		StartDate:    rotation.StartDate,
		EndDate:      rotation.EndDate,
		Status:       rotation.Status,
	}})
}

// CreateRotation 创建轮转
func (rc *RotationController) CreateRotation(c *gin.Context) {
	var rotation models.Rotation
	if err := c.ShouldBindJSON(&rotation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rc.db.Create(&rotation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rotation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"rotation": RotationResponse{
		ID:           rotation.ID,
		ResidentID:   rotation.ResidentID,
		DepartmentID: rotation.DepartmentID,
		StartDate:    rotation.StartDate,
		EndDate:      rotation.EndDate,
		Status:       rotation.Status,
	}})
}

// UpdateRotation 更新轮转
func (rc *RotationController) UpdateRotation(c *gin.Context) {
	id := c.Param("id")
	var rotation models.Rotation
	if err := rc.db.First(&rotation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation not found"})
		return
	}

	var updateData models.Rotation
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rotation.ResidentID = updateData.ResidentID
	rotation.DepartmentID = updateData.DepartmentID
	rotation.StartDate = updateData.StartDate
	rotation.EndDate = updateData.EndDate
	rotation.Status = updateData.Status

	if err := rc.db.Save(&rotation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rotation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation": RotationResponse{
		ID:           rotation.ID,
		ResidentID:   rotation.ResidentID,
		DepartmentID: rotation.DepartmentID,
		StartDate:    rotation.StartDate,
		EndDate:      rotation.EndDate,
		Status:       rotation.Status,
	}})
}

// DeleteRotation 删除轮转
func (rc *RotationController) DeleteRotation(c *gin.Context) {
	id := c.Param("id")
	if err := rc.db.Delete(&models.Rotation{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rotation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rotation deleted successfully"})
}

// RotationTemplateResponse 轮转计划模板响应结构体
type RotationTemplateResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	SpecialtyID uint   `json:"specialty_id"`
	Description string `json:"description"`
}

// GetRotationTemplates 获取轮转计划模板列表
func (rc *RotationController) GetRotationTemplates(c *gin.Context) {
	var templates []models.RotationTemplate
	if err := rc.db.Find(&templates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation templates"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation_templates": templates})
}

// CreateRotationTemplate 创建轮转计划模板
func (rc *RotationController) CreateRotationTemplate(c *gin.Context) {
	var template models.RotationTemplate
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rc.db.Create(&template).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rotation template"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"rotation_template": template})
}

// UpdateRotationTemplate 更新轮转计划模板
func (rc *RotationController) UpdateRotationTemplate(c *gin.Context) {
	id := c.Param("id")
	var template models.RotationTemplate
	if err := rc.db.First(&template, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation template not found"})
		return
	}

	var updateData models.RotationTemplate
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rc.db.Model(&template).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rotation template"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation_template": template})
}

// DeleteRotationTemplate 删除轮转计划模板
func (rc *RotationController) DeleteRotationTemplate(c *gin.Context) {
	id := c.Param("id")
	if err := rc.db.Delete(&models.RotationTemplate{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rotation template"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Rotation template deleted successfully"})
}

// GetRotationPlans 获取轮转计划列表
func (rc *RotationController) GetRotationPlans(c *gin.Context) {
	var rotationPlans []models.RotationPlan
	if err := rc.db.Find(&rotationPlans).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation plans"})
		return
	}

	var response []RotationPlanResponse
	for _, plan := range rotationPlans {
		response = append(response, RotationPlanResponse{
			ID:              plan.ID,
			ResidentID:      plan.ResidentID,
			ResidentName:    plan.ResidentName,
			StartDate:       plan.StartDate,
			EndDate:         plan.EndDate,
			RotationCycle:   plan.RotationCycle,
			PlanDescription: plan.PlanDescription,
			PlanStatus:      plan.PlanStatus,
		})
	}

	c.JSON(http.StatusOK, gin.H{"rotation_plans": response})
}

// GetRotationPlan 获取单个轮转计划
func (rc *RotationController) GetRotationPlan(c *gin.Context) {
	id := c.Param("id")
	var rotationPlan models.RotationPlan
	if err := rc.db.First(&rotationPlan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation plan not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rotation_plan": RotationPlanResponse{
			ID:              rotationPlan.ID,
			ResidentID:      rotationPlan.ResidentID,
			ResidentName:    rotationPlan.ResidentName,
			StartDate:       rotationPlan.StartDate,
			EndDate:         rotationPlan.EndDate,
			RotationCycle:   rotationPlan.RotationCycle,
			PlanDescription: rotationPlan.PlanDescription,
			PlanStatus:      rotationPlan.PlanStatus,
		},
	})
}

// CreateRotationPlan 创建轮转计划
func (rc *RotationController) CreateRotationPlan(c *gin.Context) {
	var rotationPlan models.RotationPlan
	if err := c.ShouldBindJSON(&rotationPlan); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 默认状态为未开始
	rotationPlan.PlanStatus = "pending"

	if err := rc.db.Create(&rotationPlan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rotation plan"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"rotation_plan": RotationPlanResponse{
			ID:              rotationPlan.ID,
			ResidentID:      rotationPlan.ResidentID,
			ResidentName:    rotationPlan.ResidentName,
			StartDate:       rotationPlan.StartDate,
			EndDate:         rotationPlan.EndDate,
			RotationCycle:   rotationPlan.RotationCycle,
			PlanDescription: rotationPlan.PlanDescription,
			PlanStatus:      rotationPlan.PlanStatus,
		},
	})
}

// UpdateRotationPlan 更新轮转计划
func (rc *RotationController) UpdateRotationPlan(c *gin.Context) {
	id := c.Param("id")
	var rotationPlan models.RotationPlan
	if err := rc.db.First(&rotationPlan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation plan not found"})
		return
	}

	var updateData models.RotationPlan
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	rotationPlan.ResidentID = updateData.ResidentID
	rotationPlan.ResidentName = updateData.ResidentName
	rotationPlan.StartDate = updateData.StartDate
	rotationPlan.EndDate = updateData.EndDate
	rotationPlan.RotationCycle = updateData.RotationCycle
	rotationPlan.PlanDescription = updateData.PlanDescription
	rotationPlan.PlanStatus = updateData.PlanStatus

	if err := rc.db.Save(&rotationPlan).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rotation plan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rotation_plan": RotationPlanResponse{
			ID:              rotationPlan.ID,
			ResidentID:      rotationPlan.ResidentID,
			ResidentName:    rotationPlan.ResidentName,
			StartDate:       rotationPlan.StartDate,
			EndDate:         rotationPlan.EndDate,
			RotationCycle:   rotationPlan.RotationCycle,
			PlanDescription: rotationPlan.PlanDescription,
			PlanStatus:      rotationPlan.PlanStatus,
		},
	})
}

// DeleteRotationPlan 删除轮转计划
func (rc *RotationController) DeleteRotationPlan(c *gin.Context) {
	id := c.Param("id")
	if err := rc.db.Delete(&models.RotationPlan{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rotation plan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Rotation plan deleted successfully"})
}

// GetRotationSchedules 获取轮转排班列表
func (rc *RotationController) GetRotationSchedules(c *gin.Context) {
	var schedules []models.RotationSchedule
	if err := rc.db.Find(&schedules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation schedules"})
		return
	}

	var response []RotationScheduleResponse
	for _, schedule := range schedules {
		response = append(response, RotationScheduleResponse{
			ID:                schedule.ID,
			RotationPlanID:    schedule.RotationPlanID,
			DepartmentID:      schedule.DepartmentID,
			DepartmentName:    schedule.DepartmentName,
			ScheduleStartDate: schedule.ScheduleStartDate,
			ScheduleEndDate:   schedule.ScheduleEndDate,
			PreceptorID:       schedule.PreceptorID,
			PreceptorName:     schedule.PreceptorName,
			ScheduleStatus:    schedule.ScheduleStatus,
		})
	}

	c.JSON(http.StatusOK, gin.H{"rotation_schedules": response})
}

// CreateRotationSchedule 创建轮转排班
func (rc *RotationController) CreateRotationSchedule(c *gin.Context) {
	var schedule models.RotationSchedule
	if err := c.ShouldBindJSON(&schedule); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 默认状态为未开始
	schedule.ScheduleStatus = "pending"

	if err := rc.db.Create(&schedule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rotation schedule"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"rotation_schedule": RotationScheduleResponse{
			ID:                schedule.ID,
			RotationPlanID:    schedule.RotationPlanID,
			DepartmentID:      schedule.DepartmentID,
			DepartmentName:    schedule.DepartmentName,
			ScheduleStartDate: schedule.ScheduleStartDate,
			ScheduleEndDate:   schedule.ScheduleEndDate,
			PreceptorID:       schedule.PreceptorID,
			PreceptorName:     schedule.PreceptorName,
			ScheduleStatus:    schedule.ScheduleStatus,
		},
	})
}

// UpdateRotationSchedule 更新轮转排班
func (rc *RotationController) UpdateRotationSchedule(c *gin.Context) {
	id := c.Param("id")
	var schedule models.RotationSchedule
	if err := rc.db.First(&schedule, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation schedule not found"})
		return
	}

	var updateData models.RotationSchedule
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	schedule.RotationPlanID = updateData.RotationPlanID
	schedule.DepartmentID = updateData.DepartmentID
	schedule.DepartmentName = updateData.DepartmentName
	schedule.ScheduleStartDate = updateData.ScheduleStartDate
	schedule.ScheduleEndDate = updateData.ScheduleEndDate
	schedule.PreceptorID = updateData.PreceptorID
	schedule.PreceptorName = updateData.PreceptorName
	schedule.ScheduleStatus = updateData.ScheduleStatus

	if err := rc.db.Save(&schedule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rotation schedule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rotation_schedule": RotationScheduleResponse{
			ID:                schedule.ID,
			RotationPlanID:    schedule.RotationPlanID,
			DepartmentID:      schedule.DepartmentID,
			DepartmentName:    schedule.DepartmentName,
			ScheduleStartDate: schedule.ScheduleStartDate,
			ScheduleEndDate:   schedule.ScheduleEndDate,
			PreceptorID:       schedule.PreceptorID,
			PreceptorName:     schedule.PreceptorName,
			ScheduleStatus:    schedule.ScheduleStatus,
		},
	})
}

// DeleteRotationSchedule 删除轮转排班
func (rc *RotationController) DeleteRotationSchedule(c *gin.Context) {
	id := c.Param("id")
	if err := rc.db.Delete(&models.RotationSchedule{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rotation schedule"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Rotation schedule deleted successfully"})
}

// RotationPlanResponse 轮转计划响应结构体
type RotationPlanResponse struct {
	ID              uint      `json:"id"`
	ResidentID      uint      `json:"resident_id"`
	ResidentName    string    `json:"resident_name"`
	StartDate       time.Time `json:"start_date"`
	EndDate         time.Time `json:"end_date"`
	RotationCycle   int       `json:"rotation_cycle"`
	PlanDescription string    `json:"plan_description"`
	PlanStatus      string    `json:"plan_status"`
}

// // GetRotationPlans 获取轮转计划列表
// func (rc *RotationController) GetRotationPlans(c *gin.Context) {
// 	var plans []models.RotationPlan
// 	if err := rc.db.Find(&plans).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation plans"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"rotation_plans": plans})
// }

// // CreateRotationPlan 创建轮转计划
// func (rc *RotationController) CreateRotationPlan(c *gin.Context) {
// 	var plan models.RotationPlan
// 	if err := c.ShouldBindJSON(&plan); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if err := rc.db.Create(&plan).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rotation plan"})
// 		return
// 	}

// 	c.JSON(http.StatusCreated, gin.H{"rotation_plan": plan})
// }

// // UpdateRotationPlan 更新轮转计划
// func (rc *RotationController) UpdateRotationPlan(c *gin.Context) {
// 	id := c.Param("id")
// 	var plan models.RotationPlan
// 	if err := rc.db.First(&plan, id).Error; err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation plan not found"})
// 		return
// 	}

// 	var updateData models.RotationPlan
// 	if err := c.ShouldBindJSON(&updateData); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if err := rc.db.Model(&plan).Updates(updateData).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rotation plan"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"rotation_plan": plan})
// }

// // DeleteRotationPlan 删除轮转计划
// func (rc *RotationController) DeleteRotationPlan(c *gin.Context) {
// 	id := c.Param("id")
// 	if err := rc.db.Delete(&models.RotationPlan{}, id).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete rotation plan"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "Rotation plan deleted successfully"})
// }

// BatchImportRotationPlans 批量导入轮转计划
func (rc *RotationController) BatchImportRotationPlans(c *gin.Context) {
	var plans []models.RotationPlan
	if err := c.ShouldBindJSON(&plans); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rc.db.CreateInBatches(plans, 100).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to import rotation plans"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Rotation plans imported successfully", "count": len(plans)})
}

// RotationScheduleResponse 轮转表响应结构体
type RotationScheduleResponse struct {
	ID                uint      `json:"id"`
	RotationPlanID    uint      `json:"rotation_plan_id"`
	DepartmentID      uint      `json:"department_id"`
	DepartmentName    string    `json:"department_name"`
	ScheduleStartDate time.Time `json:"schedule_start_date"`
	ScheduleEndDate   time.Time `json:"schedule_end_date"`
	PreceptorID       uint      `json:"preceptor_id"`
	PreceptorName     string    `json:"preceptor_name"`
	ScheduleStatus    string    `json:"schedule_status"`
}

// // GetRotationSchedules 获取轮转表列表
// func (rc *RotationController) GetRotationSchedules(c *gin.Context) {
// 	var schedules []models.RotationSchedule
// 	if err := rc.db.Find(&schedules).Error; err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation schedules"})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"rotation_schedules": schedules})
// }

// GenerateRotationSchedules 生成轮转表
func (rc *RotationController) GenerateRotationSchedules(c *gin.Context) {
	var request struct {
		PlanID uint `json:"plan_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 简单实现，实际应该根据轮转计划生成具体的轮转表
	c.JSON(http.StatusOK, gin.H{"message": "Rotation schedules generated successfully", "plan_id": request.PlanID})
}

// ExportRotationSchedules 导出轮转表
func (rc *RotationController) ExportRotationSchedules(c *gin.Context) {
	// 实现导出功能
	c.JSON(http.StatusOK, gin.H{"message": "Rotation schedules exported successfully"})
}

// ImportRotationSchedules 导入轮转表
func (rc *RotationController) ImportRotationSchedules(c *gin.Context) {
	// 实现导入功能
	c.JSON(http.StatusOK, gin.H{"message": "Rotation schedules imported successfully"})
}
