package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// TaskActivityController 任务活动控制器
type TaskActivityController struct {
	db *gorm.DB
}

// NewTaskActivityController 创建任务活动控制器实例
func NewTaskActivityController(db *gorm.DB) *TaskActivityController {
	return &TaskActivityController{db: db}
}

// TaskActivityResponse 任务活动响应结构体
type TaskActivityResponse struct {
	ID          uint      `json:"id"`
	TaskID      uint      `json:"task_id"`
	ResidentID  uint      `json:"resident_id"`
	Status      string    `json:"status"`
	Progress    float64   `json:"progress"`
	CompletedAt time.Time `json:"completed_at,omitempty"`
	Notes       string    `json:"notes,omitempty"`
}

// GetTaskActivities 获取任务活动列表
func (tc *TaskActivityController) GetTaskActivities(c *gin.Context) {
	var taskActivities []models.TaskActivity
	if err := tc.db.Find(&taskActivities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task activities"})
		return
	}

	var response []TaskActivityResponse
	for _, activity := range taskActivities {
		response = append(response, TaskActivityResponse{
			ID:          activity.ID,
			TaskID:      activity.TaskID,
			ResidentID:  activity.ResidentID,
			Status:      activity.Status,
			Progress:    activity.Progress,
			CompletedAt: activity.CompletedAt,
			Notes:       activity.Notes,
		})
	}

	c.JSON(http.StatusOK, gin.H{"task_activities": response})
}

// GetTaskActivity 获取单个任务活动
func (tc *TaskActivityController) GetTaskActivity(c *gin.Context) {
	id := c.Param("id")
	var taskActivity models.TaskActivity
	if err := tc.db.First(&taskActivity, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task activity not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_activity": TaskActivityResponse{
		ID:          taskActivity.ID,
		TaskID:      taskActivity.TaskID,
		ResidentID:  taskActivity.ResidentID,
		Status:      taskActivity.Status,
		Progress:    taskActivity.Progress,
		CompletedAt: taskActivity.CompletedAt,
		Notes:       taskActivity.Notes,
	}})
}

// CreateTaskActivity 创建任务活动
func (tc *TaskActivityController) CreateTaskActivity(c *gin.Context) {
	var taskActivity models.TaskActivity
	if err := c.ShouldBindJSON(&taskActivity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := tc.db.Create(&taskActivity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task activity"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"task_activity": TaskActivityResponse{
		ID:          taskActivity.ID,
		TaskID:      taskActivity.TaskID,
		ResidentID:  taskActivity.ResidentID,
		Status:      taskActivity.Status,
		Progress:    taskActivity.Progress,
		CompletedAt: taskActivity.CompletedAt,
		Notes:       taskActivity.Notes,
	}})
}

// UpdateTaskActivity 更新任务活动
func (tc *TaskActivityController) UpdateTaskActivity(c *gin.Context) {
	id := c.Param("id")
	var taskActivity models.TaskActivity
	if err := tc.db.First(&taskActivity, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task activity not found"})
		return
	}

	var updateData models.TaskActivity
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	taskActivity.TaskID = updateData.TaskID
	taskActivity.ResidentID = updateData.ResidentID
	taskActivity.Status = updateData.Status
	taskActivity.Progress = updateData.Progress
	taskActivity.CompletedAt = updateData.CompletedAt
	taskActivity.Notes = updateData.Notes

	if err := tc.db.Save(&taskActivity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task activity"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_activity": TaskActivityResponse{
		ID:          taskActivity.ID,
		TaskID:      taskActivity.TaskID,
		ResidentID:  taskActivity.ResidentID,
		Status:      taskActivity.Status,
		Progress:    taskActivity.Progress,
		CompletedAt: taskActivity.CompletedAt,
		Notes:       taskActivity.Notes,
	}})
}

// DeleteTaskActivity 删除任务活动
func (tc *TaskActivityController) DeleteTaskActivity(c *gin.Context) {
	id := c.Param("id")
	if err := tc.db.Delete(&models.TaskActivity{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task activity"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task activity deleted successfully"})
}

// TaskResponse 任务响应结构体
type TaskResponse struct {
	ID           uint      `json:"id"`
	Name         string    `json:"name"`
	DepartmentID uint      `json:"department_id,omitempty"`
	SpecialtyID  uint      `json:"specialty_id,omitempty"`
	Type         string    `json:"type"`
	Description  string    `json:"description,omitempty"`
	IsRequired   bool      `json:"is_required"`
	CreatedAt    time.Time `json:"created_at"`
}

// GetTasks 获取任务列表
func (tc *TaskActivityController) GetTasks(c *gin.Context) {
	var tasks []models.Task
	if err := tc.db.Find(&tasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get tasks"})
		return
	}

	var response []TaskResponse
	for _, task := range tasks {
		response = append(response, TaskResponse{
			ID:           task.ID,
			Name:         task.Name,
			DepartmentID: task.DepartmentID,
			SpecialtyID:  task.SpecialtyID,
			Type:         task.Type,
			Description:  task.Description,
			IsRequired:   task.IsRequired,
			CreatedAt:    task.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{"tasks": response})
}

// CreateTask 创建任务
func (tc *TaskActivityController) CreateTask(c *gin.Context) {
	var task models.Task
	if err := c.ShouldBindJSON(&task); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := tc.db.Create(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"task": TaskResponse{
		ID:           task.ID,
		Name:         task.Name,
		DepartmentID: task.DepartmentID,
		SpecialtyID:  task.SpecialtyID,
		Type:         task.Type,
		Description:  task.Description,
		IsRequired:   task.IsRequired,
		CreatedAt:    task.CreatedAt,
	}})
}

// UpdateTask 更新任务
func (tc *TaskActivityController) UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task
	if err := tc.db.First(&task, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	var updateData models.Task
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task.Name = updateData.Name
	task.DepartmentID = updateData.DepartmentID
	task.SpecialtyID = updateData.SpecialtyID
	task.Type = updateData.Type
	task.Description = updateData.Description
	task.IsRequired = updateData.IsRequired

	if err := tc.db.Save(&task).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task": TaskResponse{
		ID:           task.ID,
		Name:         task.Name,
		DepartmentID: task.DepartmentID,
		SpecialtyID:  task.SpecialtyID,
		Type:         task.Type,
		Description:  task.Description,
		IsRequired:   task.IsRequired,
		CreatedAt:    task.CreatedAt,
	}})
}

// DeleteTask 删除任务
func (tc *TaskActivityController) DeleteTask(c *gin.Context) {
	id := c.Param("id")
	if err := tc.db.Delete(&models.Task{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

// SubmitTaskActivity 提交任务活动
func (tc *TaskActivityController) SubmitTaskActivity(c *gin.Context) {
	var submission struct {
		TaskActivityID uint     `json:"task_activity_id" binding:"required"`
		Notes          string   `json:"notes,omitempty"`
		Files          []string `json:"files,omitempty"`
	}

	if err := c.ShouldBindJSON(&submission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找任务活动
	var taskActivity models.TaskActivity
	if err := tc.db.First(&taskActivity, submission.TaskActivityID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task activity not found"})
		return
	}

	// 更新任务活动状态为已提交
	taskActivity.Status = "submitted"
	taskActivity.Notes = submission.Notes
	taskActivity.CompletedAt = time.Now()

	if err := tc.db.Save(&taskActivity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit task activity"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Task activity submitted successfully",
		"task_activity": taskActivity,
	})
}

// BatchSubmitTaskActivities 批量提交任务活动
func (tc *TaskActivityController) BatchSubmitTaskActivities(c *gin.Context) {
	var submissions []struct {
		TaskActivityID uint     `json:"task_activity_id" binding:"required"`
		Notes          string   `json:"notes,omitempty"`
		Files          []string `json:"files,omitempty"`
	}

	if err := c.ShouldBindJSON(&submissions); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	successCount := 0
	now := time.Now()

	// 批量处理提交
	for _, submission := range submissions {
		result := tc.db.Model(&models.TaskActivity{}).Where("id = ?", submission.TaskActivityID).Updates(map[string]interface{}{
			"status":       "submitted",
			"notes":        submission.Notes,
			"completed_at": now,
		})

		if result.RowsAffected > 0 {
			successCount++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Batch submission completed",
		"success_count": successCount,
		"total_count":   len(submissions),
	})
}

// BatchDeleteTaskActivities 批量删除任务活动
func (tc *TaskActivityController) BatchDeleteTaskActivities(c *gin.Context) {
	var request struct {
		IDs []uint `json:"ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 批量删除任务活动
	if err := tc.db.Delete(&models.TaskActivity{}, request.IDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task activities"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task activities deleted successfully"})
}

// GetTaskActivitiesByResident 根据规培生ID获取任务活动
func (tc *TaskActivityController) GetTaskActivitiesByResident(c *gin.Context) {
	residentID := c.Param("residentId")
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("pageSize", "10")

	// 转换分页参数
	pageInt, err := strconv.Atoi(page)
	if err != nil || pageInt < 1 {
		pageInt = 1
	}
	pageSizeInt, err := strconv.Atoi(pageSize)
	if err != nil || pageSizeInt < 1 || pageSizeInt > 100 {
		pageSizeInt = 10
	}

	offset := (pageInt - 1) * pageSizeInt

	var taskActivities []models.TaskActivity
	var total int64

	// 获取总数
	err = tc.db.Model(&models.TaskActivity{}).Where("resident_id = ?", residentID).Count(&total).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task activities count"})
		return
	}

	// 查询数据
	err = tc.db.Where("resident_id = ?", residentID).Preload("Task").Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&taskActivities).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task activities"})
		return
	}

	// 转换为响应格式
	responses := make([]TaskActivityResponse, len(taskActivities))
	for i, ta := range taskActivities {
		responses[i] = TaskActivityResponse{
			ID:          ta.ID,
			TaskID:      ta.TaskID,
			ResidentID:  ta.ResidentID,
			Status:      ta.Status,
			Progress:    ta.Progress,
			CompletedAt: ta.CompletedAt,
			Notes:       ta.Notes,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"task_activities": responses,
		"total":           total,
		"page":            pageInt,
		"page_size":       pageSizeInt,
	})
}

// ApproveTaskActivity 审批任务活动
func (tc *TaskActivityController) ApproveTaskActivity(c *gin.Context) {
	id := c.Param("id")

	var request struct {
		ApprovalStatus string `json:"approval_status" binding:"required,oneof=approved rejected"`
		Feedback       string `json:"feedback"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var taskActivity models.TaskActivity
	if err := tc.db.First(&taskActivity, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task activity not found"})
		return
	}

	// 更新审批状态
	updates := map[string]interface{}{
		"status":       request.ApprovalStatus,
		"notes":        request.Feedback,
		"completed_at": time.Now(),
	}

	if err := tc.db.Model(&taskActivity).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to approve task activity"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task activity approved successfully"})
}

// GetTaskActivityStatistics 获取任务活动统计
func (tc *TaskActivityController) GetTaskActivityStatistics(c *gin.Context) {
	residentID := c.Query("residentId")
	taskID := c.Query("taskId")

	query := tc.db.Model(&models.TaskActivity{})

	if residentID != "" {
		query = query.Where("resident_id = ?", residentID)
	}

	if taskID != "" {
		query = query.Where("task_id = ?", taskID)
	}

	var stats struct {
		TotalCount     int64 `json:"total_count"`
		SubmittedCount int64 `json:"submitted_count"`
		CompletedCount int64 `json:"completed_count"`
	}

	// 获取总数
	if err := query.Count(&stats.TotalCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics"})
		return
	}

	// 获取各状态数量
	query.Where("status = ?", "submitted").Count(&stats.SubmittedCount)
	query.Where("status = ?", "completed").Count(&stats.CompletedCount)

	c.JSON(http.StatusOK, gin.H{"statistics": stats})
}

// TeachingActivityResponse 教学活动响应结构体
type TeachingActivityResponse struct {
	ID                uint      `json:"id"`
	DepartmentID      uint      `json:"department_id"`
	Name              string    `json:"name"`
	ActivityType      string    `json:"activity_type"`
	StartTime         time.Time `json:"start_time"`
	EndTime           time.Time `json:"end_time"`
	Location          string    `json:"location"`
	ResponsiblePerson string    `json:"responsible_person"`
	Description       string    `json:"description"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
}

// GetTeachingActivities 获取教学活动列表
func (tc *TaskActivityController) GetTeachingActivities(c *gin.Context) {
	departmentID := c.Query("department_id")
	status := c.Query("status")
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("pageSize", "10")

	// 转换分页参数
	pageInt, err := strconv.Atoi(page)
	if err != nil || pageInt < 1 {
		pageInt = 1
	}
	pageSizeInt, err := strconv.Atoi(pageSize)
	if err != nil || pageSizeInt < 1 || pageSizeInt > 100 {
		pageSizeInt = 10
	}

	offset := (pageInt - 1) * pageSizeInt

	var teachingActivities []models.TeachingActivity
	var total int64

	query := tc.db.Model(&models.TeachingActivity{})

	// 筛选条件
	if departmentID != "" {
		query = query.Where("department_id = ?", departmentID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get teaching activities count"})
		return
	}

	// 查询数据
	if err := query.Preload("Department").Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&teachingActivities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get teaching activities"})
		return
	}

	// 转换为响应格式
	responses := make([]TeachingActivityResponse, len(teachingActivities))
	for i, activity := range teachingActivities {
		responses[i] = TeachingActivityResponse{
			ID:                activity.ID,
			DepartmentID:      activity.DepartmentID,
			Name:              activity.Name,
			ActivityType:      activity.ActivityType,
			StartTime:         activity.StartTime,
			EndTime:           activity.EndTime,
			Location:          activity.Location,
			ResponsiblePerson: activity.ResponsiblePerson,
			Description:       activity.Description,
			Status:            activity.Status,
			CreatedAt:         activity.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"teaching_activities": responses,
		"total":               total,
		"page":                pageInt,
		"page_size":           pageSizeInt,
	})
}

// CreateTeachingActivity 创建教学活动
func (tc *TaskActivityController) CreateTeachingActivity(c *gin.Context) {
	var teachingActivity models.TeachingActivity
	if err := c.ShouldBindJSON(&teachingActivity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认状态
	if teachingActivity.Status == "" {
		teachingActivity.Status = "planned"
	}

	if err := tc.db.Create(&teachingActivity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create teaching activity"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"teaching_activity": TeachingActivityResponse{
		ID:                teachingActivity.ID,
		DepartmentID:      teachingActivity.DepartmentID,
		Name:              teachingActivity.Name,
		ActivityType:      teachingActivity.ActivityType,
		StartTime:         teachingActivity.StartTime,
		EndTime:           teachingActivity.EndTime,
		Location:          teachingActivity.Location,
		ResponsiblePerson: teachingActivity.ResponsiblePerson,
		Description:       teachingActivity.Description,
		Status:            teachingActivity.Status,
		CreatedAt:         teachingActivity.CreatedAt,
	}})
}

// UpdateTeachingActivity 更新教学活动
func (tc *TaskActivityController) UpdateTeachingActivity(c *gin.Context) {
	id := c.Param("id")
	var teachingActivity models.TeachingActivity
	if err := tc.db.First(&teachingActivity, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Teaching activity not found"})
		return
	}

	var updateData models.TeachingActivity
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新字段
	teachingActivity.Name = updateData.Name
	teachingActivity.DepartmentID = updateData.DepartmentID
	teachingActivity.ActivityType = updateData.ActivityType
	teachingActivity.StartTime = updateData.StartTime
	teachingActivity.EndTime = updateData.EndTime
	teachingActivity.Location = updateData.Location
	teachingActivity.ResponsiblePerson = updateData.ResponsiblePerson
	teachingActivity.Description = updateData.Description
	teachingActivity.Status = updateData.Status

	if err := tc.db.Save(&teachingActivity).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update teaching activity"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"teaching_activity": TeachingActivityResponse{
		ID:                teachingActivity.ID,
		DepartmentID:      teachingActivity.DepartmentID,
		Name:              teachingActivity.Name,
		ActivityType:      teachingActivity.ActivityType,
		StartTime:         teachingActivity.StartTime,
		EndTime:           teachingActivity.EndTime,
		Location:          teachingActivity.Location,
		ResponsiblePerson: teachingActivity.ResponsiblePerson,
		Description:       teachingActivity.Description,
		Status:            teachingActivity.Status,
		CreatedAt:         teachingActivity.CreatedAt,
	}})
}

// DeleteTeachingActivity 删除教学活动
func (tc *TaskActivityController) DeleteTeachingActivity(c *gin.Context) {
	id := c.Param("id")

	// 开始事务
	tx := tc.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 先删除相关的参与记录
	if err := tx.Where("teaching_activity_id = ?", id).Delete(&models.TeachingActivityParticipation{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete related participations"})
		return
	}

	// 再删除教学活动
	if err := tx.Delete(&models.TeachingActivity{}, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete teaching activity"})
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit changes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Teaching activity deleted successfully"})
}

// SignInTeachingActivity 签到教学活动
func (tc *TaskActivityController) SignInTeachingActivity(c *gin.Context) {
	id := c.Param("id")

	var request struct {
		UserID uint `json:"user_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证教学活动是否存在
	var teachingActivity models.TeachingActivity
	if err := tc.db.First(&teachingActivity, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Teaching activity not found"})
		return
	}

	// 检查是否已经签到
	var participation models.TeachingActivityParticipation
	result := tc.db.Where("teaching_activity_id = ? AND user_id = ?", id, request.UserID).First(&participation)
	if result.Error == nil {
		// 已经签到过
		c.JSON(http.StatusBadRequest, gin.H{"error": "User has already signed in for this activity"})
		return
	}

	// 创建签到记录
	now := time.Now()
	participation = models.TeachingActivityParticipation{
		TeachingActivityID: teachingActivity.ID,
		UserID:             request.UserID,
		Status:             "attended",
		SignInTime:         &now,
	}

	if err := tc.db.Create(&participation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sign in for teaching activity"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Sign in successful",
		"participation": participation,
	})
}

// EvaluateTeachingActivity 评价教学活动
func (tc *TaskActivityController) EvaluateTeachingActivity(c *gin.Context) {
	id := c.Param("id")

	var request struct {
		UserID            uint    `json:"user_id" binding:"required"`
		EvaluationScore   float64 `json:"evaluation_score" binding:"required,min=0,max=100"`
		EvaluationContent string  `json:"evaluation_content"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找参与记录
	var participation models.TeachingActivityParticipation
	if err := tc.db.Where("teaching_activity_id = ? AND user_id = ?", id, request.UserID).First(&participation).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Participation record not found"})
		return
	}

	// 更新评价信息
	participation.EvaluationScore = request.EvaluationScore
	participation.EvaluationContent = request.EvaluationContent

	if err := tc.db.Save(&participation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit evaluation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Evaluation submitted successfully",
		"participation": participation,
	})
}

// DepartmentTaskResponse 科室任务响应结构体
type DepartmentTaskResponse struct {
	ID             uint      `json:"id"`
	DepartmentID   uint      `json:"department_id"`
	TaskType       string    `json:"task_type"`
	Name           string    `json:"name"`
	TimesRequired  int       `json:"times_required"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	DepartmentName string    `json:"department_name,omitempty"`
}

// GetDepartmentTasks 获取科室任务列表
func (tc *TaskActivityController) GetDepartmentTasks(c *gin.Context) {
	departmentID := c.Query("department_id")
	taskType := c.Query("task_type")
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("pageSize", "10")

	// 转换分页参数
	pageInt, err := strconv.Atoi(page)
	if err != nil || pageInt < 1 {
		pageInt = 1
	}
	pageSizeInt, err := strconv.Atoi(pageSize)
	if err != nil || pageSizeInt < 1 || pageSizeInt > 100 {
		pageSizeInt = 10
	}

	offset := (pageInt - 1) * pageSizeInt

	var departmentTasks []models.DepartmentTask
	var total int64

	query := tc.db.Model(&models.DepartmentTask{})

	// 筛选条件
	if departmentID != "" {
		query = query.Where("department_id = ?", departmentID)
	}
	if taskType != "" {
		query = query.Where("task_type = ?", taskType)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get department tasks count"})
		return
	}

	// 查询数据
	if err := query.Preload("Department").Order("created_at DESC").Offset(offset).Limit(pageSizeInt).Find(&departmentTasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get department tasks"})
		return
	}

	// 转换为响应格式
	responses := make([]DepartmentTaskResponse, len(departmentTasks))
	for i, task := range departmentTasks {
		responses[i] = DepartmentTaskResponse{
			ID:             task.ID,
			DepartmentID:   task.DepartmentID,
			TaskType:       task.TaskType,
			Name:           task.Name,
			TimesRequired:  task.TimesRequired,
			Description:    task.Description,
			CreatedAt:      task.CreatedAt,
			DepartmentName: task.Department.Name,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"department_tasks": responses,
		"total":            total,
		"page":             pageInt,
		"page_size":        pageSizeInt,
	})
}

// CreateDepartmentTask 创建科室任务
func (tc *TaskActivityController) CreateDepartmentTask(c *gin.Context) {
	var departmentTask models.DepartmentTask
	if err := c.ShouldBindJSON(&departmentTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认值
	if departmentTask.TimesRequired <= 0 {
		departmentTask.TimesRequired = 1
	}

	if err := tc.db.Create(&departmentTask).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create department task"})
		return
	}

	// 预加载部门信息
	if err := tc.db.Preload("Department").First(&departmentTask, departmentTask.ID).Error; err != nil {
		// 即使预加载失败，也返回创建的任务信息
		c.JSON(http.StatusCreated, gin.H{"department_task": DepartmentTaskResponse{
			ID:            departmentTask.ID,
			DepartmentID:  departmentTask.DepartmentID,
			TaskType:      departmentTask.TaskType,
			Name:          departmentTask.Name,
			TimesRequired: departmentTask.TimesRequired,
			Description:   departmentTask.Description,
			CreatedAt:     departmentTask.CreatedAt,
		}})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"department_task": DepartmentTaskResponse{
		ID:             departmentTask.ID,
		DepartmentID:   departmentTask.DepartmentID,
		TaskType:       departmentTask.TaskType,
		Name:           departmentTask.Name,
		TimesRequired:  departmentTask.TimesRequired,
		Description:    departmentTask.Description,
		CreatedAt:      departmentTask.CreatedAt,
		DepartmentName: departmentTask.Department.Name,
	}})
}

// UpdateDepartmentTask 更新科室任务
func (tc *TaskActivityController) UpdateDepartmentTask(c *gin.Context) {
	id := c.Param("id")
	var departmentTask models.DepartmentTask
	if err := tc.db.First(&departmentTask, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department task not found"})
		return
	}

	var updateData models.DepartmentTask
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新字段
	departmentTask.DepartmentID = updateData.DepartmentID
	departmentTask.TaskType = updateData.TaskType
	departmentTask.Name = updateData.Name
	departmentTask.TimesRequired = updateData.TimesRequired
	departmentTask.Description = updateData.Description

	if err := tc.db.Save(&departmentTask).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update department task"})
		return
	}

	// 预加载部门信息
	tc.db.Preload("Department").First(&departmentTask, departmentTask.ID)

	c.JSON(http.StatusOK, gin.H{"department_task": DepartmentTaskResponse{
		ID:             departmentTask.ID,
		DepartmentID:   departmentTask.DepartmentID,
		TaskType:       departmentTask.TaskType,
		Name:           departmentTask.Name,
		TimesRequired:  departmentTask.TimesRequired,
		Description:    departmentTask.Description,
		CreatedAt:      departmentTask.CreatedAt,
		DepartmentName: departmentTask.Department.Name,
	}})
}

// DeleteDepartmentTask 删除科室任务
func (tc *TaskActivityController) DeleteDepartmentTask(c *gin.Context) {
	id := c.Param("id")

	if err := tc.db.Delete(&models.DepartmentTask{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete department task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Department task deleted successfully"})
}
