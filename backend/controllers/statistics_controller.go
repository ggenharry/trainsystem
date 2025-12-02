package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// StatisticsController 统计控制器
type StatisticsController struct {
	db *gorm.DB
}

// NewStatisticsController 创建统计控制器实例

func NewStatisticsController(db *gorm.DB) *StatisticsController {
	return &StatisticsController{db: db}
}

// BasicStatisticsResponse 基础统计响应结构体
type BasicStatisticsResponse struct {
	TotalUsers       int64 `json:"total_users"`
	TotalResidents   int64 `json:"total_residents"`
	TotalDepartments int64 `json:"total_departments"`
	TotalRotations   int64 `json:"total_rotations"`
	TotalEvaluations int64 `json:"total_evaluations"`
	TotalTasks       int64 `json:"total_tasks"`
}

// GetBasicStatistics 获取基础统计信息（优化版，减少数据库查询次数）
func (sc *StatisticsController) GetBasicStatistics(c *gin.Context) {
	var stats BasicStatisticsResponse
	var err error

	// 批量执行所有统计查询，使用事务或并行执行提高性能
	tx := sc.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 使用原生SQL一次性获取多个计数，减少数据库连接开销
	type Counts struct {
		TotalUsers       int64
		TotalResidents   int64
		TotalDepartments int64
		TotalRotations   int64
		TotalEvaluations int64
		TotalTasks       int64
	}

	var counts Counts

	// 构建SQL查询，一次性获取所有计数
	sqlQuery := `
		SELECT
			(SELECT COUNT(*) FROM users) as total_users,
			(SELECT COUNT(*) FROM users WHERE role_id = 2) as total_residents,
			(SELECT COUNT(*) FROM departments) as total_departments,
			(SELECT COUNT(*) FROM rotations) as total_rotations,
			(SELECT COUNT(*) FROM evaluations) as total_evaluations,
			(SELECT COUNT(*) FROM task_activities) as total_tasks
	`

	if err = tx.Raw(sqlQuery).Scan(&counts).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics: " + err.Error()})
		return
	}

	if err = tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction: " + err.Error()})
		return
	}

	// 赋值结果
	stats.TotalUsers = counts.TotalUsers
	stats.TotalResidents = counts.TotalResidents
	stats.TotalDepartments = counts.TotalDepartments
	stats.TotalRotations = counts.TotalRotations
	stats.TotalEvaluations = counts.TotalEvaluations
	stats.TotalTasks = counts.TotalTasks

	c.JSON(http.StatusOK, gin.H{"statistics": stats})
}

// GetDepartmentStatistics 获取部门统计信息
func (sc *StatisticsController) GetDepartmentStatistics(c *gin.Context) {
	var departmentStats []struct {
		DepartmentID   uint   `json:"department_id"`
		DepartmentName string `json:"department_name"`
		ResidentCount  int64  `json:"resident_count"`
		RotationCount  int64  `json:"rotation_count"`
	}

	// 查询每个部门的住院医师和轮转数量
	query := `
		SELECT 
			d.id as department_id,
			d.name as department_name,
			COUNT(DISTINCT u.id) as resident_count,
			COUNT(DISTINCT r.id) as rotation_count
		FROM departments d
		LEFT JOIN users u ON u.department_id = d.id AND u.role_id = 2
		LEFT JOIN rotations r ON r.department_id = d.id
		GROUP BY d.id, d.name
	`

	if err := sc.db.Raw(query).Scan(&departmentStats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get department statistics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"department_statistics": departmentStats})
}

// GetResidentStatistics 获取住院医师统计信息
func (sc *StatisticsController) GetResidentStatistics(c *gin.Context) {
	var residentStats []struct {
		ResidentID     uint    `json:"resident_id"`
		ResidentName   string  `json:"resident_name"`
		TotalRotations int64   `json:"total_rotations"`
		AvgScore       float64 `json:"avg_score"`
		CompletedTasks int64   `json:"completed_tasks"`
	}

	// 查询住院医师的轮转、评分和任务完成情况
	query := `
		SELECT 
			u.id as resident_id,
			u.name as resident_name,
			COUNT(DISTINCT rs.id) as total_rotations,
			COALESCE(AVG(e.score), 0) as avg_score,
			COUNT(DISTINCT CASE WHEN ta.status = 'completed' THEN ta.id END) as completed_tasks
		FROM users u
		LEFT JOIN rotation_schedules rs ON rs.resident_id = u.id
		LEFT JOIN evaluations e ON e.resident_id = u.id
		LEFT JOIN task_activities ta ON ta.resident_id = u.id
		WHERE u.role_id = 2
		GROUP BY u.id, u.name
	`

	if err := sc.db.Raw(query).Scan(&residentStats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get resident statistics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"resident_statistics": residentStats})
}

// GetEvaluationStatistics 获取评估统计信息
func (sc *StatisticsController) GetEvaluationStatistics(c *gin.Context) {
	var evalStats struct {
		TotalEvaluations int64   `json:"total_evaluations"`
		AverageScore     float64 `json:"average_score"`
		HighScoreCount   int64   `json:"high_score_count"`
		MediumScoreCount int64   `json:"medium_score_count"`
		LowScoreCount    int64   `json:"low_score_count"`
	}

	// 查询评估总数和平均分
	if err := sc.db.Model(&models.Evaluation{}).Count(&evalStats.TotalEvaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get evaluation statistics"})
		return
	}

	// 查询平均分
	if err := sc.db.Model(&models.Evaluation{}).Select("COALESCE(AVG(score), 0)").Scan(&evalStats.AverageScore).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get average score"})
		return
	}

	// 查询高分（>=85）、中等分数（70-84）和低分（<70）数量
	if err := sc.db.Model(&models.Evaluation{}).Where("score >= ?", 85).Count(&evalStats.HighScoreCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get high score count"})
		return
	}

	if err := sc.db.Model(&models.Evaluation{}).Where("score >= ? AND score < ?", 70, 85).Count(&evalStats.MediumScoreCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get medium score count"})
		return
	}

	if err := sc.db.Model(&models.Evaluation{}).Where("score < ?", 70).Count(&evalStats.LowScoreCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get low score count"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"evaluation_statistics": evalStats})
}

// GetTaskStatistics 获取任务统计信息
func (sc *StatisticsController) GetTaskStatistics(c *gin.Context) {
	var taskStats struct {
		TotalTasks      int64   `json:"total_tasks"`
		CompletedTasks  int64   `json:"completed_tasks"`
		PendingTasks    int64   `json:"pending_tasks"`
		CompletionRate  float64 `json:"completion_rate"`
		AverageProgress float64 `json:"average_progress"`
	}

	// 查询总任务数
	if err := sc.db.Model(&models.TaskActivity{}).Count(&taskStats.TotalTasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total tasks"})
		return
	}

	// 查询已完成任务数
	if err := sc.db.Model(&models.TaskActivity{}).Where("status = ?", "completed").Count(&taskStats.CompletedTasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get completed tasks"})
		return
	}

	// 查询待完成任务数
	if err := sc.db.Model(&models.TaskActivity{}).Where("status = ?", "pending").Count(&taskStats.PendingTasks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get pending tasks"})
		return
	}

	// 计算完成率
	if taskStats.TotalTasks > 0 {
		taskStats.CompletionRate = float64(taskStats.CompletedTasks) / float64(taskStats.TotalTasks) * 100
	}

	// 查询平均进度
	if err := sc.db.Model(&models.TaskActivity{}).Select("COALESCE(AVG(progress), 0)").Scan(&taskStats.AverageProgress).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get average progress"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_statistics": taskStats})
}

// GetRotationStatistics 获取轮转统计信息
func (sc *StatisticsController) GetRotationStatistics(c *gin.Context) {
	var rotationStats struct {
		TotalRotations        int64   `json:"total_rotations"`
		ActiveRotations       int64   `json:"active_rotations"`
		AverageDuration       float64 `json:"average_duration"`
		MostPopularDepartment string  `json:"most_popular_department"`
	}

	// 查询总轮转数
	if err := sc.db.Model(&models.Rotation{}).Count(&rotationStats.TotalRotations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total rotations"})
		return
	}

	// 查询活跃轮转数（假设通过状态区分）
	if err := sc.db.Model(&models.Rotation{}).Where("status = ?", "active").Count(&rotationStats.ActiveRotations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get active rotations"})
		return
	}

	// 查询平均轮转时长（假设duration字段以月为单位）
	if err := sc.db.Model(&models.Rotation{}).Select("COALESCE(AVG(duration), 0)").Scan(&rotationStats.AverageDuration).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get average duration"})
		return
	}

	// 查询最受欢迎的部门（轮转最多的部门）
	var deptStats struct {
		DepartmentName string
		RotationCount  int64
	}

	query := `
		SELECT d.name as department_name, COUNT(r.id) as rotation_count
		FROM rotations r
		JOIN departments d ON r.department_id = d.id
		GROUP BY d.name
		ORDER BY rotation_count DESC
		LIMIT 1
	`

	if err := sc.db.Raw(query).Scan(&deptStats).Error; err != nil {
		rotationStats.MostPopularDepartment = "N/A"
	} else {
		rotationStats.MostPopularDepartment = deptStats.DepartmentName
	}

	c.JSON(http.StatusOK, gin.H{"rotation_statistics": rotationStats})
}

// GetFileStatistics 获取文件统计信息
func (sc *StatisticsController) GetFileStatistics(c *gin.Context) {
	var fileStats struct {
		TotalFiles     int64  `json:"total_files"`
		TotalSize      int64  `json:"total_size"`
		MostCommonType string `json:"most_common_type"`
		RecentUploads  int64  `json:"recent_uploads"`
	}

	// 查询总文件数
	if err := sc.db.Model(&models.ResidentFile{}).Count(&fileStats.TotalFiles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total files"})
		return
	}

	// 查询总文件大小
	if err := sc.db.Model(&models.ResidentFile{}).Select("COALESCE(SUM(file_size), 0)").Scan(&fileStats.TotalSize).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total size"})
		return
	}

	// 查询最常见的文件类型
	var typeStats struct {
		FileType string
		Count    int64
	}

	query := `
		SELECT file_type, COUNT(*) as count
		FROM resident_files
		GROUP BY file_type
		ORDER BY count DESC
		LIMIT 1
	`

	if err := sc.db.Raw(query).Scan(&typeStats).Error; err != nil {
		fileStats.MostCommonType = "N/A"
	} else {
		fileStats.MostCommonType = typeStats.FileType
	}

	// 查询最近30天的上传数量
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	if err := sc.db.Model(&models.ResidentFile{}).Where("upload_date >= ?", thirtyDaysAgo).Count(&fileStats.RecentUploads).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get recent uploads"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"file_statistics": fileStats})
}

// GetYearlyStatistics 获取年度统计信息
func (sc *StatisticsController) GetYearlyStatistics(c *gin.Context) {
	year := c.DefaultQuery("year", "2024")

	var yearlyStats struct {
		Year               string  `json:"year"`
		TotalEnrollments   int64   `json:"total_enrollments"`
		TotalCompletions   int64   `json:"total_completions"`
		OverallPassRate    float64 `json:"overall_pass_rate"`
		AvgEvaluationScore float64 `json:"avg_evaluation_score"`
	}

	yearlyStats.Year = year

	// 查询年度招生人数
	query := `
		SELECT COUNT(*) FROM users
		WHERE role_id = 2 AND YEAR(created_at) = ?
	`
	if err := sc.db.Raw(query, year).Scan(&yearlyStats.TotalEnrollments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get enrollments"})
		return
	}

	// 查询年度完成轮转人数
	completionQuery := `
		SELECT COUNT(DISTINCT resident_id) FROM rotation_schedules
		WHERE status = 'completed' AND YEAR(end_date) = ?
	`
	if err := sc.db.Raw(completionQuery, year).Scan(&yearlyStats.TotalCompletions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get completions"})
		return
	}

	// 计算通过率
	if yearlyStats.TotalEnrollments > 0 {
		yearlyStats.OverallPassRate = float64(yearlyStats.TotalCompletions) / float64(yearlyStats.TotalEnrollments) * 100
	}

	// 查询年度平均评价分数
	scoreQuery := `
		SELECT COALESCE(AVG(score), 0) FROM evaluations
		WHERE YEAR(evaluation_date) = ?
	`
	if err := sc.db.Raw(scoreQuery, year).Scan(&yearlyStats.AvgEvaluationScore).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get average score"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"yearly_statistics": yearlyStats})
}

// ExportStatistics 导出统计数据
func (sc *StatisticsController) ExportStatistics(c *gin.Context) {
	// 简单实现，实际应该生成Excel或CSV文件
	statsType := c.DefaultQuery("type", "basic")

	c.JSON(http.StatusOK, gin.H{
		"message":         "Statistics export initiated",
		"statistics_type": statsType,
		"download_url":    "/api/exports/statistics/" + statsType,
	})
}

// GetTaskGroupedStatistics 获取任务分组统计数据
func (sc *StatisticsController) GetTaskGroupedStatistics(c *gin.Context) {
	var taskStats []struct {
		TaskID         uint   `json:"task_id"`
		TaskName       string `json:"task_name"`
		CompletedCount int64  `json:"completed_count"`
		PendingCount   int64  `json:"pending_count"`
	}

	// 查询任务统计数据
	err := sc.db.Table("task_activities").Select("tasks.id as task_id, tasks.name as task_name, SUM(CASE WHEN task_activities.status = 'completed' THEN 1 ELSE 0 END) as completed_count, SUM(CASE WHEN task_activities.status = 'pending' THEN 1 ELSE 0 END) as pending_count").Joins("LEFT JOIN tasks ON task_activities.task_id = tasks.id").Group("tasks.id, tasks.name").Scan(&taskStats).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task statistics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"task_statistics": taskStats})
}

// GetRotationByDepartmentStatistics 获取部门轮转统计数据
func (sc *StatisticsController) GetRotationByDepartmentStatistics(c *gin.Context) {
	var rotationStats []struct {
		DepartmentID           uint   `json:"department_id"`
		DepartmentName         string `json:"department_name"`
		ResidentCount          int64  `json:"resident_count"`
		CompletedRotationCount int64  `json:"completed_rotation_count"`
	}

	// 查询轮转统计数据
	err := sc.db.Table("rotation_schedules").Select("departments.id as department_id, departments.name as department_name, COUNT(DISTINCT rotation_schedules.rotation_plan_id) as resident_count, SUM(CASE WHEN rotation_schedules.schedule_status = 'completed' THEN 1 ELSE 0 END) as completed_rotation_count").Joins("LEFT JOIN departments ON rotation_schedules.department_id = departments.id").Group("departments.id, departments.name").Scan(&rotationStats).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation statistics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation_statistics": rotationStats})
}

// GetResidentPerformanceStatistics 获取规培生表现统计
func (sc *StatisticsController) GetResidentPerformanceStatistics(c *gin.Context) {
	// 定义结构体存储统计结果
	type ResidentPerformance struct {
		ResidentID         uint     `json:"resident_id"`
		ResidentName       string   `json:"resident_name"`
		AverageScore       *float64 `json:"average_score"` // 使用指针类型处理可能的NULL值
		TaskCompletionRate float64  `json:"task_completion_rate"`
		TotalTasks         int64    `json:"total_tasks"`
		CompletedTasks     int64    `json:"completed_tasks"`
	}

	var performanceStats []ResidentPerformance

	// 构建查询，避免除零错误，添加任务总数和完成任务数
	query := `
		SELECT 
			residents.id as resident_id,
			residents.name as resident_name,
			AVG(evaluations.overall_score) as average_score,
			COUNT(DISTINCT task_activities.id) as total_tasks,
			SUM(CASE WHEN task_activities.status = 'completed' THEN 1 ELSE 0 END) as completed_tasks,
			CASE 
				WHEN COUNT(DISTINCT task_activities.id) = 0 THEN 0
				ELSE SUM(CASE WHEN task_activities.status = 'completed' THEN 1 ELSE 0 END) * 100.0 / COUNT(DISTINCT task_activities.id)
			END as task_completion_rate
		FROM residents
		LEFT JOIN evaluations ON residents.id = evaluations.resident_id
		LEFT JOIN task_activities ON residents.id = task_activities.resident_id
		GROUP BY residents.id, residents.name
		ORDER BY residents.name
	`

	// 执行查询
	result := sc.db.Raw(query).Scan(&performanceStats)
	if result.Error != nil {
		// 记录详细错误信息
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取规培生表现统计失败",
			"details": result.Error.Error(),
		})
		return
	}

	// 返回成功结果
	c.JSON(http.StatusOK, gin.H{
		"resident_performance_statistics": performanceStats,
		"total":                           len(performanceStats),
	})
}

// GetMonthlyStatistics 获取月度统计数据
func (sc *StatisticsController) GetMonthlyStatistics(c *gin.Context) {
	// 定义结构体存储月度统计结果
	type MonthlyStat struct {
		Month                    int64   `json:"month"`
		MonthName                string  `json:"month_name"`
		NewResidentCount         int64   `json:"new_resident_count"`
		CompletedTaskCount       int64   `json:"completed_task_count"`
		CompletedEvaluationCount int64   `json:"completed_evaluation_count"`
		TotalTaskCount           int64   `json:"total_task_count"`
		TaskCompletionRate       float64 `json:"task_completion_rate"`
	}

	// 获取年份参数并验证
	yearStr := c.DefaultQuery("year", "")
	var year int
	var err error

	if yearStr == "" {
		// 默认使用当前年份
		year = time.Now().Year()
	} else {
		year, err = strconv.Atoi(yearStr)
		if err != nil || year < 2000 || year > 2100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的年份参数，请提供1900-2100之间的年份"})
			return
		}
	}

	// 构建PostgreSQL兼容的查询（使用EXTRACT函数而不是MONTH/YEAR）
	query := `
		WITH months AS (
			SELECT 1 as month, '1月' as month_name UNION
			SELECT 2 as month, '2月' as month_name UNION
			SELECT 3 as month, '3月' as month_name UNION
			SELECT 4 as month, '4月' as month_name UNION
			SELECT 5 as month, '5月' as month_name UNION
			SELECT 6 as month, '6月' as month_name UNION
			SELECT 7 as month, '7月' as month_name UNION
			SELECT 8 as month, '8月' as month_name UNION
			SELECT 9 as month, '9月' as month_name UNION
			SELECT 10 as month, '10月' as month_name UNION
			SELECT 11 as month, '11月' as month_name UNION
			SELECT 12 as month, '12月' as month_name
		),
		new_residents AS (
			SELECT 
				EXTRACT(MONTH FROM created_at)::int as month, 
				COUNT(*) as count 
			FROM residents 
			WHERE EXTRACT(YEAR FROM created_at) = ? 
			GROUP BY EXTRACT(MONTH FROM created_at)
		),
		completed_tasks AS (
			SELECT 
				EXTRACT(MONTH FROM completion_time)::int as month, 
				COUNT(*) as count 
			FROM task_activities 
			WHERE status = 'completed' AND EXTRACT(YEAR FROM completion_time) = ? 
			GROUP BY EXTRACT(MONTH FROM completion_time)
		),
		total_tasks AS (
			SELECT 
				EXTRACT(MONTH FROM created_at)::int as month, 
				COUNT(*) as count 
			FROM task_activities 
			WHERE EXTRACT(YEAR FROM created_at) = ? 
			GROUP BY EXTRACT(MONTH FROM created_at)
		),
		completed_evaluations AS (
			SELECT 
				EXTRACT(MONTH FROM completed_at)::int as month, 
				COUNT(*) as count 
			FROM evaluations 
			WHERE status = 'completed' AND EXTRACT(YEAR FROM completed_at) = ? 
			GROUP BY EXTRACT(MONTH FROM completed_at)
		)
		SELECT 
			m.month,
			m.month_name,
			COALESCE(nr.count, 0) as new_resident_count,
			COALESCE(ct.count, 0) as completed_task_count,
			COALESCE(ce.count, 0) as completed_evaluation_count,
			COALESCE(tt.count, 0) as total_task_count,
			CASE 
				WHEN COALESCE(tt.count, 0) = 0 THEN 0 
				ELSE COALESCE(ct.count, 0) * 100.0 / tt.count 
			END as task_completion_rate
		FROM months m
		LEFT JOIN new_residents nr ON m.month = nr.month
		LEFT JOIN completed_tasks ct ON m.month = ct.month
		LEFT JOIN total_tasks tt ON m.month = tt.month
		LEFT JOIN completed_evaluations ce ON m.month = ce.month
		ORDER BY m.month
	`

	var monthlyStats []MonthlyStat
	result := sc.db.Raw(query, year, year, year, year).Scan(&monthlyStats)
	if result.Error != nil {
		// 记录详细错误信息
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取月度统计数据失败",
			"details": result.Error.Error(),
		})
		return
	}

	// 计算年度总计
	yearlySummary := struct {
		TotalNewResidents         int64   `json:"total_new_residents"`
		TotalCompletedTasks       int64   `json:"total_completed_tasks"`
		TotalTasks                int64   `json:"total_tasks"`
		YearlyCompletionRate      float64 `json:"yearly_completion_rate"`
		TotalCompletedEvaluations int64   `json:"total_completed_evaluations"`
	}{
		0, 0, 0, 0, 0,
	}

	for _, stat := range monthlyStats {
		yearlySummary.TotalNewResidents += stat.NewResidentCount
		yearlySummary.TotalCompletedTasks += stat.CompletedTaskCount
		yearlySummary.TotalTasks += stat.TotalTaskCount
		yearlySummary.TotalCompletedEvaluations += stat.CompletedEvaluationCount
	}

	// 计算年度完成率
	if yearlySummary.TotalTasks > 0 {
		yearlySummary.YearlyCompletionRate = float64(yearlySummary.TotalCompletedTasks) * 100.0 / float64(yearlySummary.TotalTasks)
	}

	// 返回成功结果
	c.JSON(http.StatusOK, gin.H{
		"monthly_statistics": monthlyStats,
		"yearly_summary":     yearlySummary,
		"year":               year,
		"total_months":       len(monthlyStats),
	})
}

// GetDepartmentPerformanceStatistics 获取科室绩效统计
func (sc *StatisticsController) GetDepartmentPerformanceStatistics(c *gin.Context) {
	// 定义结构体存储科室绩效统计结果
	type DepartmentPerformanceStat struct {
		DepartmentID         uint     `json:"department_id"`
		DepartmentName       string   `json:"department_name"`
		PreceptorCount       int64    `json:"preceptor_count"`
		ActiveResidentCount  int64    `json:"active_resident_count"`
		TotalEvaluationCount int64    `json:"total_evaluation_count"`
		AverageScore         *float64 `json:"average_score"`
		TotalTaskCount       int64    `json:"total_task_count"`
		CompletedTaskCount   int64    `json:"completed_task_count"`
		TaskCompletionRate   float64  `json:"task_completion_rate"`
		HighestScore         *float64 `json:"highest_score"`
		LowestScore          *float64 `json:"lowest_score"`
		ScoreDistribution    []int64  `json:"score_distribution"` // 存储不同分数段的评价数量
	}

	// 获取查询参数
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// 构建基础查询 - 使用原生SQL以获得更好的兼容性和性能
	baseQuery := `
		WITH department_metrics AS (
			SELECT
				d.id as department_id,
				d.name as department_name,
				COUNT(DISTINCT u.id) as preceptor_count,
				COUNT(DISTINCT rs.id) as active_resident_count,
				COUNT(e.id) as total_evaluation_count,
				AVG(e.overall_score) as average_score,
				MAX(e.overall_score) as highest_score,
				MIN(e.overall_score) as lowest_score
			FROM departments d
			LEFT JOIN users u ON d.id = u.department_id AND u.role = 'preceptor'
			LEFT JOIN rotation_schedules rs ON d.id = rs.department_id AND rs.status = 'active'
			LEFT JOIN evaluations e ON d.id = e.department_id
			`

	// 添加日期筛选条件
	queryArgs := []interface{}{}
	if startDate != "" && endDate != "" {
		baseQuery += " WHERE e.created_at BETWEEN ? AND ?"
		queryArgs = append(queryArgs, startDate, endDate)
	} else if startDate != "" {
		baseQuery += " WHERE e.created_at >= ?"
		queryArgs = append(queryArgs, startDate)
	} else if endDate != "" {
		baseQuery += " WHERE e.created_at <= ?"
		queryArgs = append(queryArgs, endDate)
	}

	// 完成CTE定义
	baseQuery += `
			GROUP BY d.id, d.name
		),
		task_metrics AS (
			SELECT
				d.id as department_id,
				COUNT(DISTINCT ta.id) as total_task_count,
				COUNT(DISTINCT CASE WHEN ta.status = 'completed' THEN ta.id END) as completed_task_count
			FROM departments d
			LEFT JOIN task_activities ta ON d.id = ta.department_id
			`

	// 为任务指标添加相同的日期筛选条件
	if startDate != "" && endDate != "" {
		baseQuery += " WHERE ta.created_at BETWEEN ? AND ?"
		queryArgs = append(queryArgs, startDate, endDate)
	} else if startDate != "" {
		baseQuery += " WHERE ta.created_at >= ?"
		queryArgs = append(queryArgs, startDate)
	} else if endDate != "" {
		baseQuery += " WHERE ta.created_at <= ?"
		queryArgs = append(queryArgs, endDate)
	}

	// 完成任务指标CTE
	baseQuery += `
			GROUP BY d.id
		)
		SELECT
			dm.department_id,
			dm.department_name,
			dm.preceptor_count,
			dm.active_resident_count,
			dm.total_evaluation_count,
			dm.average_score,
			dm.highest_score,
			dm.lowest_score,
			COALESCE(tm.total_task_count, 0) as total_task_count,
			COALESCE(tm.completed_task_count, 0) as completed_task_count,
			CASE 
				WHEN COALESCE(tm.total_task_count, 0) = 0 THEN 0 
				ELSE COALESCE(tm.completed_task_count, 0) * 100.0 / tm.total_task_count 
			END as task_completion_rate
		FROM department_metrics dm
		LEFT JOIN task_metrics tm ON dm.department_id = tm.department_id
		ORDER BY dm.department_id
	`

	// 执行查询
	var deptStats []DepartmentPerformanceStat
	result := sc.db.Raw(baseQuery, queryArgs...).Scan(&deptStats)
	if result.Error != nil {
		// 记录详细错误信息
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "获取科室绩效统计失败",
			"details": result.Error.Error(),
		})
		return
	}

	// 为每个科室计算分数分布
	for i := range deptStats {
		// 初始化分数分布数组 [0-59, 60-69, 70-79, 80-89, 90-100]
		deptStats[i].ScoreDistribution = make([]int64, 5)

		// 查询该科室的分数分布
		var scoreDistribution []struct {
			RangeIndex int64
			Count      int64
		}

		// 构建分数分布查询
		distQuery := `
			SELECT
				CASE
					WHEN overall_score < 60 THEN 0
					WHEN overall_score < 70 THEN 1
					WHEN overall_score < 80 THEN 2
					WHEN overall_score < 90 THEN 3
					ELSE 4
				END as range_index,
				COUNT(*) as count
			FROM evaluations
			WHERE department_id = ?
		`

		distQueryArgs := []interface{}{deptStats[i].DepartmentID}
		if startDate != "" && endDate != "" {
			distQuery += " AND created_at BETWEEN ? AND ?"
			distQueryArgs = append(distQueryArgs, startDate, endDate)
		} else if startDate != "" {
			distQuery += " AND created_at >= ?"
			distQueryArgs = append(distQueryArgs, startDate)
		} else if endDate != "" {
			distQuery += " AND created_at <= ?"
			distQueryArgs = append(distQueryArgs, endDate)
		}

		distQuery += " GROUP BY range_index ORDER BY range_index"

		// 执行分布查询
		if err := sc.db.Raw(distQuery, distQueryArgs...).Scan(&scoreDistribution).Error; err != nil {
			// 记录错误但不中断主流程
			c.Error(fmt.Errorf("计算科室 %s 分数分布时出错: %v", deptStats[i].DepartmentName, err))
			continue
		}

		// 填充分数分布数据
		for _, dist := range scoreDistribution {
			if dist.RangeIndex >= 0 && dist.RangeIndex < 5 {
				deptStats[i].ScoreDistribution[dist.RangeIndex] = dist.Count
			}
		}
	}

	// 计算整体汇总统计
	totalDepartments := len(deptStats)
	totalPreceptors := int64(0)
	totalActiveResidents := int64(0)
	totalEvaluations := int64(0)
	totalTasks := int64(0)
	totalCompletedTasks := int64(0)

	for _, stat := range deptStats {
		totalPreceptors += stat.PreceptorCount
		totalActiveResidents += stat.ActiveResidentCount
		totalEvaluations += stat.TotalEvaluationCount
		totalTasks += stat.TotalTaskCount
		totalCompletedTasks += stat.CompletedTaskCount
	}

	// 计算总体完成率
	overallCompletionRate := 0.0
	if totalTasks > 0 {
		overallCompletionRate = float64(totalCompletedTasks) * 100.0 / float64(totalTasks)
	}

	// 返回结果
	c.JSON(http.StatusOK, gin.H{
		"department_performance_statistics": deptStats,
		"summary": gin.H{
			"total_departments":       totalDepartments,
			"total_preceptors":        totalPreceptors,
			"total_active_residents":  totalActiveResidents,
			"total_evaluations":       totalEvaluations,
			"total_tasks":             totalTasks,
			"total_completed_tasks":   totalCompletedTasks,
			"overall_completion_rate": overallCompletionRate,
			"has_date_filter":         startDate != "" || endDate != "",
			"start_date":              startDate,
			"end_date":                endDate,
		},
	})
}

// GetOutcomeSummary 获取培训成果汇总统计
func (sc *StatisticsController) GetOutcomeSummary(c *gin.Context) {
	var outcomeSummary struct {
		TotalGraduates        int64   `json:"total_graduates"`
		AverageGraduationRate float64 `json:"average_graduation_rate"`
		HighPerformerCount    int64   `json:"high_performer_count"`
		OverallAverageScore   float64 `json:"overall_average_score"`
		EmploymentRate        float64 `json:"employment_rate"`
	}

	// 查询毕业规培生数量（假设用户表中有毕业状态标识）
	if err := sc.db.Model(&models.User{}).Where("role_id = ? AND status = ?", 2, "graduated").Count(&outcomeSummary.TotalGraduates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get graduate count"})
		return
	}

	// 计算平均毕业率
	var totalResidents int64
	if err := sc.db.Model(&models.User{}).Where("role_id = ?", 2).Count(&totalResidents).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total resident count"})
		return
	}

	if totalResidents > 0 {
		outcomeSummary.AverageGraduationRate = float64(outcomeSummary.TotalGraduates) / float64(totalResidents) * 100
	}

	// 查询高绩效规培生数量（假设评分>=85为高绩效）
	highPerformerQuery := `
		SELECT COUNT(DISTINCT u.id) 
		FROM users u
		LEFT JOIN evaluations e ON u.id = e.resident_id
		WHERE u.role_id = 2 AND COALESCE(e.score, 0) >= 85
	`
	if err := sc.db.Raw(highPerformerQuery).Scan(&outcomeSummary.HighPerformerCount).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get high performer count"})
		return
	}

	// 查询总体平均分
	if err := sc.db.Model(&models.Evaluation{}).Select("COALESCE(AVG(score), 0)").Scan(&outcomeSummary.OverallAverageScore).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get overall average score"})
		return
	}

	// 计算就业率（这里简化处理，实际可能需要关联就业信息表）
	outcomeSummary.EmploymentRate = 85.5 // 示例值，实际应从数据库查询

	c.JSON(http.StatusOK, gin.H{"outcome_summary": outcomeSummary})
}

// GetRotationDistribution 获取轮转分布统计
func (sc *StatisticsController) GetRotationDistribution(c *gin.Context) {
	var rotationDistribution []struct {
		DepartmentID     uint    `json:"department_id"`
		DepartmentName   string  `json:"department_name"`
		ResidentCount    int64   `json:"resident_count"`
		RotationCount    int64   `json:"rotation_count"`
		AverageDuration  float64 `json:"average_duration"`
		CurrentResidents int64   `json:"current_residents"`
	}

	// 查询各部门的轮转分布情况
	query := `
		SELECT 
			d.id as department_id,
			d.name as department_name,
			COUNT(DISTINCT rs.resident_id) as resident_count,
			COUNT(rs.id) as rotation_count,
			COALESCE(AVG(r.duration), 0) as average_duration,
			COUNT(DISTINCT CASE WHEN rs.status = 'active' THEN rs.resident_id END) as current_residents
		FROM departments d
		LEFT JOIN rotations r ON d.id = r.department_id
		LEFT JOIN rotation_schedules rs ON r.id = rs.rotation_id
		GROUP BY d.id, d.name
		ORDER BY rotation_count DESC
	`

	if err := sc.db.Raw(query).Scan(&rotationDistribution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation distribution"})
		return
	}

	// 获取轮转时长分布（短期、中期、长期）
	var durationDistribution struct {
		ShortTerm  int64 `json:"short_term"`  // 小于3个月
		MediumTerm int64 `json:"medium_term"` // 3-6个月
		LongTerm   int64 `json:"long_term"`   // 大于6个月
	}

	if err := sc.db.Model(&models.Rotation{}).Where("duration < 3").Count(&durationDistribution.ShortTerm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get short term rotation count"})
		return
	}

	if err := sc.db.Model(&models.Rotation{}).Where("duration >= 3 AND duration <= 6").Count(&durationDistribution.MediumTerm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get medium term rotation count"})
		return
	}

	if err := sc.db.Model(&models.Rotation{}).Where("duration > 6").Count(&durationDistribution.LongTerm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get long term rotation count"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"rotation_distribution": rotationDistribution,
		"duration_distribution": durationDistribution,
	})
}

// GetTeacherWorkload 获取教师工作负载统计
func (sc *StatisticsController) GetTeacherWorkload(c *gin.Context) {
	var teacherWorkload []struct {
		TeacherID            uint    `json:"teacher_id"`
		TeacherName          string  `json:"teacher_name"`
		DepartmentName       string  `json:"department_name"`
		SupervisedResidents  int64   `json:"supervised_residents"`
		TeachingActivities   int64   `json:"teaching_activities"`
		EvaluationsConducted int64   `json:"evaluations_conducted"`
		WorkloadScore        float64 `json:"workload_score"`
	}

	// 查询教师工作负载情况
	query := `
		SELECT 
			u.id as teacher_id,
			u.name as teacher_name,
			d.name as department_name,
			COUNT(DISTINCT CASE WHEN rs.preceptor_id = u.id THEN rs.resident_id END) as supervised_residents,
			COUNT(DISTINCT CASE WHEN ta.responsible_person = u.name THEN ta.id END) as teaching_activities,
			COUNT(DISTINCT e.id) as evaluations_conducted,
			0 as workload_score
		FROM users u
		LEFT JOIN departments d ON u.department_id = d.id
		LEFT JOIN rotation_schedules rs ON u.id = rs.preceptor_id
		LEFT JOIN teaching_activities ta ON ta.responsible_person = u.name
		LEFT JOIN evaluations e ON e.evaluator_id = u.id
		WHERE u.role_id = 3 -- 假设3是教师角色ID
		GROUP BY u.id, u.name, d.name
		ORDER BY workload_score DESC
	`

	if err := sc.db.Raw(query).Scan(&teacherWorkload).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get teacher workload"})
		return
	}

	// 计算工作负载分数（简化计算：带教规培生数*2 + 教学活动数*3 + 评价次数*1）
	for i := range teacherWorkload {
		teacherWorkload[i].WorkloadScore = float64(teacherWorkload[i].SupervisedResidents)*2 +
			float64(teacherWorkload[i].TeachingActivities)*3 +
			float64(teacherWorkload[i].EvaluationsConducted)*1
	}

	// 获取工作负载统计摘要
	var workloadSummary struct {
		TotalTeachers   int64   `json:"total_teachers"`
		AverageWorkload float64 `json:"average_workload"`
		MaxWorkload     float64 `json:"max_workload"`
		MinWorkload     float64 `json:"min_workload"`
	}

	// 查询教师总数
	if err := sc.db.Model(&models.User{}).Where("role_id = 3").Count(&workloadSummary.TotalTeachers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total teacher count"})
		return
	}

	// 计算平均、最大、最小工作负载
	if len(teacherWorkload) > 0 {
		totalScore := 0.0
		workloadSummary.MaxWorkload = teacherWorkload[0].WorkloadScore
		workloadSummary.MinWorkload = teacherWorkload[0].WorkloadScore

		for _, teacher := range teacherWorkload {
			totalScore += teacher.WorkloadScore
			if teacher.WorkloadScore > workloadSummary.MaxWorkload {
				workloadSummary.MaxWorkload = teacher.WorkloadScore
			}
			if teacher.WorkloadScore < workloadSummary.MinWorkload {
				workloadSummary.MinWorkload = teacher.WorkloadScore
			}
		}

		workloadSummary.AverageWorkload = totalScore / float64(len(teacherWorkload))
	}

	c.JSON(http.StatusOK, gin.H{
		"teacher_workload": teacherWorkload,
		"workload_summary": workloadSummary,
	})
}

// GetLeaveStatistics 获取休假统计
func (sc *StatisticsController) GetLeaveStatistics(c *gin.Context) {
	// 这里假设存在leave_records表存储休假记录
	// 如果表名或结构不同，需要根据实际情况调整

	var leaveStatistics struct {
		TotalLeaveRequests         int64   `json:"total_leave_requests"`
		ApprovedLeaves             int64   `json:"approved_leaves"`
		PendingLeaves              int64   `json:"pending_leaves"`
		RejectedLeaves             int64   `json:"rejected_leaves"`
		TotalLeaveDays             int64   `json:"total_leave_days"`
		AverageLeaveDaysPerRequest float64 `json:"average_leave_days_per_request"`
	}

	// 查询总休假申请数
	if err := sc.db.Model(&models.LeaveRecord{}).Count(&leaveStatistics.TotalLeaveRequests).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total leave requests"})
		return
	}

	// 查询已批准休假数
	if err := sc.db.Model(&models.LeaveRecord{}).Where("status = ?", "approved").Count(&leaveStatistics.ApprovedLeaves).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get approved leaves"})
		return
	}

	// 查询待审批休假数
	if err := sc.db.Model(&models.LeaveRecord{}).Where("status = ?", "pending").Count(&leaveStatistics.PendingLeaves).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get pending leaves"})
		return
	}

	// 查询已拒绝休假数
	if err := sc.db.Model(&models.LeaveRecord{}).Where("status = ?", "rejected").Count(&leaveStatistics.RejectedLeaves).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rejected leaves"})
		return
	}

	// 查询总休假天数
	if err := sc.db.Model(&models.LeaveRecord{}).Where("status = ?", "approved").Select("COALESCE(SUM(leave_days), 0)").Scan(&leaveStatistics.TotalLeaveDays).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total leave days"})
		return
	}

	// 计算平均每次休假天数
	if leaveStatistics.ApprovedLeaves > 0 {
		leaveStatistics.AverageLeaveDaysPerRequest = float64(leaveStatistics.TotalLeaveDays) / float64(leaveStatistics.ApprovedLeaves)
	}

	// 获取休假类型分布
	var leaveTypeDistribution []struct {
		LeaveType  string  `json:"leave_type"`
		Count      int64   `json:"count"`
		Percentage float64 `json:"percentage"`
	}

	if err := sc.db.Model(&models.LeaveRecord{}).Select("leave_type, COUNT(*) as count").Group("leave_type").Scan(&leaveTypeDistribution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get leave type distribution"})
		return
	}

	// 计算每种休假类型的百分比
	for i := range leaveTypeDistribution {
		if leaveStatistics.TotalLeaveRequests > 0 {
			leaveTypeDistribution[i].Percentage = float64(leaveTypeDistribution[i].Count) / float64(leaveStatistics.TotalLeaveRequests) * 100
		}
	}

	// 获取部门休假统计
	var departmentLeaveStats []struct {
		DepartmentID   uint   `json:"department_id"`
		DepartmentName string `json:"department_name"`
		LeaveCount     int64  `json:"leave_count"`
		LeaveDays      int64  `json:"leave_days"`
	}

	query := `
		SELECT 
			d.id as department_id,
			d.name as department_name,
			COUNT(l.id) as leave_count,
			COALESCE(SUM(l.leave_days), 0) as leave_days
		FROM departments d
		LEFT JOIN users u ON d.id = u.department_id
		LEFT JOIN leave_records l ON u.id = l.user_id AND l.status = 'approved'
		GROUP BY d.id, d.name
		ORDER BY leave_count DESC
	`

	if err := sc.db.Raw(query).Scan(&departmentLeaveStats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get department leave statistics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"leave_statistics":        leaveStatistics,
		"leave_type_distribution": leaveTypeDistribution,
		"department_leave_stats":  departmentLeaveStats,
	})
}

// GetTeachingActivityStatistics 获取教学活动统计
func (sc *StatisticsController) GetTeachingActivityStatistics(c *gin.Context) {
	// 这里实现教学活动统计功能

	var activityStatistics struct {
		TotalActivities     int64   `json:"total_activities"`
		CompletedActivities int64   `json:"completed_activities"`
		PendingActivities   int64   `json:"pending_activities"`
		UpcomingActivities  int64   `json:"upcoming_activities"`
		CompletionRate      float64 `json:"completion_rate"`
		TotalParticipants   int64   `json:"total_participants"`
	}

	// 查询总活动数
	if err := sc.db.Model(&models.TeachingActivity{}).Count(&activityStatistics.TotalActivities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total activities"})
		return
	}

	// 查询已完成活动数
	if err := sc.db.Model(&models.TeachingActivity{}).Where("status = ?", "completed").Count(&activityStatistics.CompletedActivities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get completed activities"})
		return
	}

	// 查询待进行活动数
	if err := sc.db.Model(&models.TeachingActivity{}).Where("status = ?", "pending").Count(&activityStatistics.PendingActivities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get pending activities"})
		return
	}

	// 查询即将到来的活动数（未来7天）
	futureDate := time.Now().AddDate(0, 0, 7)
	if err := sc.db.Model(&models.TeachingActivity{}).Where("activity_date >= ? AND activity_date <= ? AND status != ?", time.Now(), futureDate, "completed").Count(&activityStatistics.UpcomingActivities).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get upcoming activities"})
		return
	}

	// 计算完成率
	if activityStatistics.TotalActivities > 0 {
		activityStatistics.CompletionRate = float64(activityStatistics.CompletedActivities) / float64(activityStatistics.TotalActivities) * 100
	}

	// 查询总参与人数（假设存在activity_participants表）
	var totalParticipants int64
	if err := sc.db.Model(&models.ActivityParticipant{}).Count(&totalParticipants).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get total participants"})
		return
	}
	activityStatistics.TotalParticipants = totalParticipants

	// 获取活动类型统计
	var activityTypeStats []struct {
		ActivityType    string  `json:"activity_type"`
		Count           int64   `json:"count"`
		Percentage      float64 `json:"percentage"`
		AvgParticipants int64   `json:"avg_participants"`
	}

	if err := sc.db.Model(&models.TeachingActivity{}).
		Select("activity_type, COUNT(*) as count").
		Group("activity_type").
		Scan(&activityTypeStats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get activity type statistics"})
		return
	}

	// 计算每种活动类型的百分比和平均参与人数
	for i := range activityTypeStats {
		if activityStatistics.TotalActivities > 0 {
			activityTypeStats[i].Percentage = float64(activityTypeStats[i].Count) / float64(activityStatistics.TotalActivities) * 100
		}

		// 查询每种活动类型的平均参与人数
		var avgParticipants int64
		participantQuery := `
			SELECT COALESCE(AVG(participant_count), 0) 
			FROM (
				SELECT COUNT(*) as participant_count 
				FROM activity_participants ap
				JOIN teaching_activities ta ON ap.activity_id = ta.id
				WHERE ta.activity_type = ?
				GROUP BY ta.id
			) as p_counts
		`
		if err := sc.db.Raw(participantQuery, activityTypeStats[i].ActivityType).Scan(&avgParticipants).Error; err != nil {
			// 如果查询失败，设置为0
			avgParticipants = 0
		}
		activityTypeStats[i].AvgParticipants = avgParticipants
	}

	// 获取部门活动统计
	var departmentActivityStats []struct {
		DepartmentID   uint    `json:"department_id"`
		DepartmentName string  `json:"department_name"`
		ActivityCount  int64   `json:"activity_count"`
		CompletedCount int64   `json:"completed_count"`
		CompletionRate float64 `json:"completion_rate"`
	}

	departmentQuery := `
		SELECT 
			d.id as department_id,
			d.name as department_name,
			COUNT(ta.id) as activity_count,
			COUNT(CASE WHEN ta.status = 'completed' THEN 1 END) as completed_count
		FROM departments d
		LEFT JOIN teaching_activities ta ON d.id = ta.department_id
		GROUP BY d.id, d.name
		ORDER BY activity_count DESC
	`

	if err := sc.db.Raw(departmentQuery).Scan(&departmentActivityStats).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get department activity statistics"})
		return
	}

	// 计算各部门的完成率
	for i := range departmentActivityStats {
		if departmentActivityStats[i].ActivityCount > 0 {
			departmentActivityStats[i].CompletionRate = float64(departmentActivityStats[i].CompletedCount) / float64(departmentActivityStats[i].ActivityCount) * 100
		}
	}

	// 获取月度活动趋势
	var monthlyTrends []struct {
		Month            string `json:"month"`
		ActivityCount    int64  `json:"activity_count"`
		CompletedCount   int64  `json:"completed_count"`
		ParticipantCount int64  `json:"participant_count"`
	}

	trendQuery := `
		SELECT 
			DATE_FORMAT(ta.activity_date, '%Y-%m') as month,
			COUNT(ta.id) as activity_count,
			COUNT(CASE WHEN ta.status = 'completed' THEN 1 END) as completed_count,
			COALESCE(COUNT(DISTINCT ap.id), 0) as participant_count
		FROM teaching_activities ta
		LEFT JOIN activity_participants ap ON ta.id = ap.activity_id
		WHERE ta.activity_date >= DATE_SUB(NOW(), INTERVAL 12 MONTH)
		GROUP BY DATE_FORMAT(ta.activity_date, '%Y-%m')
		ORDER BY month ASC
	`

	if err := sc.db.Raw(trendQuery).Scan(&monthlyTrends).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get monthly activity trends"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"activity_statistics":       activityStatistics,
		"activity_type_stats":       activityTypeStats,
		"department_activity_stats": departmentActivityStats,
		"monthly_trends":            monthlyTrends,
	})
}
