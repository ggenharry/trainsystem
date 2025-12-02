package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// BaseController 基础控制器
type BaseController struct {
	db *gorm.DB
}

// NewBaseController 创建基础控制器实例
func NewBaseController(db *gorm.DB) *BaseController {
	return &BaseController{db: db}
}

// HealthCheck 健康检查
func (bc *BaseController) HealthCheck(c *gin.Context) {
	// 检查数据库连接
	if err := bc.db.Exec("SELECT 1").Error; err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "error",
			"message": "Database connection failed",
			"error":   err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"message": "Service is healthy",
	})
}

// GetSystemInfo 获取系统信息
func (bc *BaseController) GetSystemInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"name":    "Train System Backend",
		"version": "1.0.0",
		"status":  "running",
	})
}

// NotFoundHandler 404处理
func (bc *BaseController) NotFoundHandler(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{
		"error":   "Not Found",
		"message": "The requested resource was not found",
	})
}

// ErrorHandler 错误处理
func (bc *BaseController) ErrorHandler(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, gin.H{
		"error":   "Internal Server Error",
		"message": "An unexpected error occurred",
	})
}

// BaseResponse 基地响应结构体
type BaseResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// GetBases 获取规培基地列表
func (bc *BaseController) GetBases(c *gin.Context) {
	var bases []models.Base
	if err := bc.db.Find(&bases).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get bases"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"bases": bases})
}

// GetBase 获取单个规培基地
func (bc *BaseController) GetBase(c *gin.Context) {
	id := c.Param("id")
	var base models.Base
	if err := bc.db.First(&base, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Base not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"base": base})
}

// CreateBase 创建规培基地
func (bc *BaseController) CreateBase(c *gin.Context) {
	var base models.Base
	if err := c.ShouldBindJSON(&base); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := bc.db.Create(&base).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create base"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"base": base})
}

// UpdateBase 更新规培基地
func (bc *BaseController) UpdateBase(c *gin.Context) {
	id := c.Param("id")
	var base models.Base
	if err := bc.db.First(&base, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Base not found"})
		return
	}

	var updateData models.Base
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := bc.db.Model(&base).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update base"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"base": base})
}

// DeleteBase 删除规培基地
func (bc *BaseController) DeleteBase(c *gin.Context) {
	id := c.Param("id")
	if err := bc.db.Delete(&models.Base{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete base"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Base deleted successfully"})
}

// SpecialtyBaseResponse 专业基地响应结构体
type SpecialtyBaseResponse struct {
	ID        uint   `json:"id"`
	BaseID    uint   `json:"base_id"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	Specialty string `json:"specialty"`
}

// GetSpecialtyBases 获取专业基地列表
func (bc *BaseController) GetSpecialtyBases(c *gin.Context) {
	var specialtyBases []models.SpecialtyBase
	if err := bc.db.Find(&specialtyBases).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get specialty bases"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"specialty_bases": specialtyBases})
}

// GetSpecialtyBase 获取单个专业基地
func (bc *BaseController) GetSpecialtyBase(c *gin.Context) {
	id := c.Param("id")
	var specialtyBase models.SpecialtyBase
	if err := bc.db.First(&specialtyBase, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Specialty base not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"specialty_base": specialtyBase})
}

// CreateSpecialtyBase 创建专业基地
func (bc *BaseController) CreateSpecialtyBase(c *gin.Context) {
	var specialtyBase models.SpecialtyBase
	if err := c.ShouldBindJSON(&specialtyBase); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := bc.db.Create(&specialtyBase).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create specialty base"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"specialty_base": specialtyBase})
}

// UpdateSpecialtyBase 更新专业基地
func (bc *BaseController) UpdateSpecialtyBase(c *gin.Context) {
	id := c.Param("id")
	var specialtyBase models.SpecialtyBase
	if err := bc.db.First(&specialtyBase, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Specialty base not found"})
		return
	}

	var updateData models.SpecialtyBase
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := bc.db.Model(&specialtyBase).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update specialty base"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"specialty_base": specialtyBase})
}

// DeleteSpecialtyBase 删除专业基地
func (bc *BaseController) DeleteSpecialtyBase(c *gin.Context) {
	id := c.Param("id")
	if err := bc.db.Delete(&models.SpecialtyBase{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete specialty base"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Specialty base deleted successfully"})
}
