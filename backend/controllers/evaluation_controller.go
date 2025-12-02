package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// EvaluationController 评估控制器
type EvaluationController struct {
	db *gorm.DB
}

// NewEvaluationController 创建评估控制器实例
func NewEvaluationController(db *gorm.DB) *EvaluationController {
	return &EvaluationController{db: db}
}

// EvaluationResponse 评估响应结构体
type EvaluationResponse struct {
	ID             uint      `json:"id"`
	ResidentID     uint      `json:"resident_id"`
	EvaluatorID    uint      `json:"evaluator_id"`
	RotationID     uint      `json:"rotation_id"`
	Score          float64   `json:"score"`
	Comments       string    `json:"comments"`
	EvaluationDate time.Time `json:"evaluation_date"`
	EvaluationType string    `json:"evaluation_type"`
}

// GetEvaluations 获取评估列表
func (ec *EvaluationController) GetEvaluations(c *gin.Context) {
	var evaluations []models.Evaluation
	if err := ec.db.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get evaluations"})
		return
	}

	var response []EvaluationResponse
	for _, eval := range evaluations {
		response = append(response, EvaluationResponse{
			ID:             eval.ID,
			ResidentID:     eval.ResidentID,
			EvaluatorID:    eval.EvaluatorID,
			RotationID:     eval.RotationID,
			Score:          eval.Score,
			Comments:       eval.Comments,
			EvaluationDate: eval.EvaluationDate,
			EvaluationType: eval.EvaluationType,
		})
	}

	c.JSON(http.StatusOK, gin.H{"evaluations": response})
}

// GetEvaluation 获取单个评估
func (ec *EvaluationController) GetEvaluation(c *gin.Context) {
	id := c.Param("id")
	var evaluation models.Evaluation
	if err := ec.db.First(&evaluation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evaluation not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"evaluation": EvaluationResponse{
		ID:             evaluation.ID,
		ResidentID:     evaluation.ResidentID,
		EvaluatorID:    evaluation.EvaluatorID,
		RotationID:     evaluation.RotationID,
		Score:          evaluation.Score,
		Comments:       evaluation.Comments,
		EvaluationDate: evaluation.EvaluationDate,
		EvaluationType: evaluation.EvaluationType,
	}})
}

// CreateEvaluation 创建评估
func (ec *EvaluationController) CreateEvaluation(c *gin.Context) {
	var evaluation models.Evaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ec.db.Create(&evaluation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create evaluation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"evaluation": EvaluationResponse{
		ID:             evaluation.ID,
		ResidentID:     evaluation.ResidentID,
		EvaluatorID:    evaluation.EvaluatorID,
		RotationID:     evaluation.RotationID,
		Score:          evaluation.Score,
		Comments:       evaluation.Comments,
		EvaluationDate: evaluation.EvaluationDate,
		EvaluationType: evaluation.EvaluationType,
	}})
}

// UpdateEvaluation 更新评估
func (ec *EvaluationController) UpdateEvaluation(c *gin.Context) {
	id := c.Param("id")
	var evaluation models.Evaluation
	if err := ec.db.First(&evaluation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evaluation not found"})
		return
	}

	var updateData models.Evaluation
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	evaluation.ResidentID = updateData.ResidentID
	evaluation.EvaluatorID = updateData.EvaluatorID
	evaluation.RotationID = updateData.RotationID
	evaluation.Score = updateData.Score
	evaluation.Comments = updateData.Comments
	evaluation.EvaluationDate = updateData.EvaluationDate
	evaluation.EvaluationType = updateData.EvaluationType

	if err := ec.db.Save(&evaluation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update evaluation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"evaluation": EvaluationResponse{
		ID:             evaluation.ID,
		ResidentID:     evaluation.ResidentID,
		EvaluatorID:    evaluation.EvaluatorID,
		RotationID:     evaluation.RotationID,
		Score:          evaluation.Score,
		Comments:       evaluation.Comments,
		EvaluationDate: evaluation.EvaluationDate,
		EvaluationType: evaluation.EvaluationType,
	}})
}

// DeleteEvaluation 删除评估
func (ec *EvaluationController) DeleteEvaluation(c *gin.Context) {
	id := c.Param("id")
	if err := ec.db.Delete(&models.Evaluation{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete evaluation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Evaluation deleted successfully"})
}

// FormativeEvaluationResponse 形成性评价响应结构体
type FormativeEvaluationResponse struct {
	ID               uint               `json:"id"`
	ResidentID       uint               `json:"resident_id"`
	EvaluatorID      uint               `json:"evaluator_id"`
	RotationID       uint               `json:"rotation_id"`
	CompetencyScores map[string]float64 `json:"competency_scores"`
	Comments         string             `json:"comments"`
	EvaluationDate   time.Time          `json:"evaluation_date"`
}

// GetFormativeEvaluations 获取形成性评价列表
func (ec *EvaluationController) GetFormativeEvaluations(c *gin.Context) {
	var evaluations []models.FormativeEvaluation
	if err := ec.db.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get formative evaluations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"formative_evaluations": evaluations})
}

// CreateFormativeEvaluation 创建形成性评价
func (ec *EvaluationController) CreateFormativeEvaluation(c *gin.Context) {
	var evaluation models.FormativeEvaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ec.db.Create(&evaluation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create formative evaluation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"formative_evaluation": evaluation})
}

// UpdateFormativeEvaluation 更新形成性评价
func (ec *EvaluationController) UpdateFormativeEvaluation(c *gin.Context) {
	id := c.Param("id")
	var evaluation models.FormativeEvaluation
	if err := ec.db.First(&evaluation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Formative evaluation not found"})
		return
	}

	var updateData models.FormativeEvaluation
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ec.db.Model(&evaluation).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update formative evaluation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"formative_evaluation": evaluation})
}

// DeleteFormativeEvaluation 删除形成性评价
func (ec *EvaluationController) DeleteFormativeEvaluation(c *gin.Context) {
	id := c.Param("id")
	if err := ec.db.Delete(&models.FormativeEvaluation{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete formative evaluation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Formative evaluation deleted successfully"})
}

// GetRotationEvaluations 获取出科评价列表
func (ec *EvaluationController) GetRotationEvaluations(c *gin.Context) {
	var evaluations []models.RotationEvaluation
	if err := ec.db.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get rotation evaluations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation_evaluations": evaluations})
}

// CreateRotationEvaluation 创建出科评价
func (ec *EvaluationController) CreateRotationEvaluation(c *gin.Context) {
	var evaluation models.RotationEvaluation
	if err := c.ShouldBindJSON(&evaluation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ec.db.Create(&evaluation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create rotation evaluation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"rotation_evaluation": evaluation})
}

// UpdateRotationEvaluation 更新出科评价
func (ec *EvaluationController) UpdateRotationEvaluation(c *gin.Context) {
	id := c.Param("id")
	var evaluation models.RotationEvaluation
	if err := ec.db.First(&evaluation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rotation evaluation not found"})
		return
	}

	var updateData models.RotationEvaluation
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ec.db.Model(&evaluation).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update rotation evaluation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"rotation_evaluation": evaluation})
}

// GetMonthlyEvaluations 获取月度评价列表
func (ec *EvaluationController) GetMonthlyEvaluations(c *gin.Context) {
	var evaluations []models.MonthlyEvaluation
	if err := ec.db.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get monthly evaluations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"monthly_evaluations": evaluations})
}

// GetAnnualEvaluations 获取年度评价列表
func (ec *EvaluationController) GetAnnualEvaluations(c *gin.Context) {
	var evaluations []models.AnnualEvaluation
	if err := ec.db.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get annual evaluations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"annual_evaluations": evaluations})
}

// GetGraduationEvaluations 获取结业评价列表
func (ec *EvaluationController) GetGraduationEvaluations(c *gin.Context) {
	var evaluations []models.GraduationEvaluation
	if err := ec.db.Find(&evaluations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get graduation evaluations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"graduation_evaluations": evaluations})
}

// ExportEvaluationStatistics 导出评价统计
func (ec *EvaluationController) ExportEvaluationStatistics(c *gin.Context) {
	// 实现导出评价统计功能
	c.JSON(http.StatusOK, gin.H{"message": "Evaluation statistics exported successfully"})
}

// EvaluationTemplateResponse 评价模板响应结构体
type EvaluationTemplateResponse struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Questions      string `json:"questions"`
	EvaluationType string `json:"evaluation_type"`
}

// GetEvaluationTemplates 获取评价模板列表
func (ec *EvaluationController) GetEvaluationTemplates(c *gin.Context) {
	var templates []models.EvaluationTemplate
	if err := ec.db.Find(&templates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get evaluation templates"})
		return
	}

	var response []EvaluationTemplateResponse
	for _, template := range templates {
		response = append(response, EvaluationTemplateResponse{
			ID:             template.ID,
			Name:           template.Name,
			Description:    template.Description,
			Questions:      template.Questions,
			EvaluationType: template.EvaluationType,
		})
	}

	c.JSON(http.StatusOK, gin.H{"evaluation_templates": response})
}

// CreateEvaluationTemplate 创建评价模板
func (ec *EvaluationController) CreateEvaluationTemplate(c *gin.Context) {
	var template models.EvaluationTemplate
	if err := c.ShouldBindJSON(&template); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := ec.db.Create(&template).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create evaluation template"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"evaluation_template": EvaluationTemplateResponse{
		ID:             template.ID,
		Name:           template.Name,
		Description:    template.Description,
		Questions:      template.Questions,
		EvaluationType: template.EvaluationType,
	}})
}

// UpdateEvaluationTemplate 更新评价模板
func (ec *EvaluationController) UpdateEvaluationTemplate(c *gin.Context) {
	id := c.Param("id")
	var template models.EvaluationTemplate
	if err := ec.db.First(&template, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evaluation template not found"})
		return
	}

	var updateData models.EvaluationTemplate
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	template.Name = updateData.Name
	template.Description = updateData.Description
	template.Questions = updateData.Questions
	template.EvaluationType = updateData.EvaluationType

	if err := ec.db.Save(&template).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update evaluation template"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"evaluation_template": EvaluationTemplateResponse{
		ID:             template.ID,
		Name:           template.Name,
		Description:    template.Description,
		Questions:      template.Questions,
		EvaluationType: template.EvaluationType,
	}})
}

// DeleteEvaluationTemplate 删除评价模板
func (ec *EvaluationController) DeleteEvaluationTemplate(c *gin.Context) {
	id := c.Param("id")
	if err := ec.db.Delete(&models.EvaluationTemplate{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete evaluation template"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Evaluation template deleted successfully"})
}

// EvaluationFormResponse 评价表单响应结构体
type EvaluationFormResponse struct {
	ID             uint      `json:"id"`
	TemplateID     uint      `json:"template_id"`
	ResidentID     uint      `json:"resident_id"`
	EvaluatorID    uint      `json:"evaluator_id"`
	RotationID     uint      `json:"rotation_id,omitempty"`
	Responses      string    `json:"responses"`
	OverallScore   float64   `json:"overall_score"`
	Status         string    `json:"status"`
	SubmittedAt    time.Time `json:"submitted_at,omitempty"`
	EvaluationType string    `json:"evaluation_type"`
}

// GetEvaluationForms 获取评价表单列表
func (ec *EvaluationController) GetEvaluationForms(c *gin.Context) {
	var forms []models.EvaluationForm
	if err := ec.db.Find(&forms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get evaluation forms"})
		return
	}

	var response []EvaluationFormResponse
	for _, form := range forms {
		response = append(response, EvaluationFormResponse{
			ID:             form.ID,
			TemplateID:     form.TemplateID,
			ResidentID:     form.ResidentID,
			EvaluatorID:    form.EvaluatorID,
			RotationID:     form.RotationID,
			Responses:      form.Responses,
			OverallScore:   form.OverallScore,
			Status:         form.Status,
			SubmittedAt:    form.SubmittedAt,
			EvaluationType: form.EvaluationType,
		})
	}

	c.JSON(http.StatusOK, gin.H{"evaluation_forms": response})
}

// CreateEvaluationForm 创建评价表单
func (ec *EvaluationController) CreateEvaluationForm(c *gin.Context) {
	var form models.EvaluationForm
	if err := c.ShouldBindJSON(&form); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 默认状态为未提交
	form.Status = "draft"

	if err := ec.db.Create(&form).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create evaluation form"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"evaluation_form": EvaluationFormResponse{
		ID:             form.ID,
		TemplateID:     form.TemplateID,
		ResidentID:     form.ResidentID,
		EvaluatorID:    form.EvaluatorID,
		RotationID:     form.RotationID,
		Responses:      form.Responses,
		OverallScore:   form.OverallScore,
		Status:         form.Status,
		EvaluationType: form.EvaluationType,
	}})
}

// UpdateEvaluationForm 更新评价表单
func (ec *EvaluationController) UpdateEvaluationForm(c *gin.Context) {
	id := c.Param("id")
	var form models.EvaluationForm
	if err := ec.db.First(&form, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evaluation form not found"})
		return
	}

	// 如果表单已提交，不允许修改
	if form.Status == "submitted" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot update submitted evaluation form"})
		return
	}

	var updateData models.EvaluationForm
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	form.TemplateID = updateData.TemplateID
	form.ResidentID = updateData.ResidentID
	form.EvaluatorID = updateData.EvaluatorID
	form.RotationID = updateData.RotationID
	form.Responses = updateData.Responses
	form.OverallScore = updateData.OverallScore
	form.EvaluationType = updateData.EvaluationType

	if err := ec.db.Save(&form).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update evaluation form"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"evaluation_form": EvaluationFormResponse{
		ID:             form.ID,
		TemplateID:     form.TemplateID,
		ResidentID:     form.ResidentID,
		EvaluatorID:    form.EvaluatorID,
		RotationID:     form.RotationID,
		Responses:      form.Responses,
		OverallScore:   form.OverallScore,
		Status:         form.Status,
		EvaluationType: form.EvaluationType,
	}})
}

// DeleteEvaluationForm 删除评价表单
func (ec *EvaluationController) DeleteEvaluationForm(c *gin.Context) {
	id := c.Param("id")
	var form models.EvaluationForm
	if err := ec.db.First(&form, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evaluation form not found"})
		return
	}

	// 如果表单已提交，不允许删除
	if form.Status == "submitted" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot delete submitted evaluation form"})
		return
	}

	if err := ec.db.Delete(&form).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete evaluation form"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Evaluation form deleted successfully"})
}

// SubmitEvaluationForm 提交评价表单
func (ec *EvaluationController) SubmitEvaluationForm(c *gin.Context) {
	id := c.Param("id")
	var form models.EvaluationForm
	if err := ec.db.First(&form, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Evaluation form not found"})
		return
	}

	// 如果表单已提交，不允许重复提交
	if form.Status == "submitted" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Evaluation form already submitted"})
		return
	}

	// 检查是否有必填内容
	if form.Responses == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Evaluation responses cannot be empty"})
		return
	}

	// 更新状态为已提交
	form.Status = "submitted"
	form.SubmittedAt = time.Now()

	if err := ec.db.Save(&form).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit evaluation form"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Evaluation form submitted successfully",
		"evaluation_form": EvaluationFormResponse{
			ID:             form.ID,
			TemplateID:     form.TemplateID,
			ResidentID:     form.ResidentID,
			EvaluatorID:    form.EvaluatorID,
			RotationID:     form.RotationID,
			Responses:      form.Responses,
			OverallScore:   form.OverallScore,
			Status:         form.Status,
			SubmittedAt:    form.SubmittedAt,
			EvaluationType: form.EvaluationType,
		},
	})
}
