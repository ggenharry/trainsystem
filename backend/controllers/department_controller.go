package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// DepartmentController 部门控制器
type DepartmentController struct {
	db *gorm.DB
}

// NewDepartmentController 创建部门控制器实例
func NewDepartmentController(db *gorm.DB) *DepartmentController {
	return &DepartmentController{db: db}
}

// DepartmentResponse 部门响应结构体
type DepartmentResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Code        string `json:"code"`
	Description string `json:"description"`
}

// GetDepartments 获取部门列表
func (dc *DepartmentController) GetDepartments(c *gin.Context) {
	var departments []models.Department
	if err := dc.db.Find(&departments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get departments"})
		return
	}

	var response []DepartmentResponse
	for _, dept := range departments {
		response = append(response, DepartmentResponse{
			ID:          dept.ID,
			Name:        dept.Name,
			Code:        dept.Code,
			Description: dept.Description,
		})
	}

	c.JSON(http.StatusOK, gin.H{"departments": response})
}

// GetDepartment 获取单个部门
func (dc *DepartmentController) GetDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.Department
	if err := dc.db.First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"department": DepartmentResponse{
		ID:          department.ID,
		Name:        department.Name,
		Code:        department.Code,
		Description: department.Description,
	}})
}

// CreateDepartment 创建部门
func (dc *DepartmentController) CreateDepartment(c *gin.Context) {
	var department models.Department
	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := dc.db.Create(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create department"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"department": DepartmentResponse{
		ID:          department.ID,
		Name:        department.Name,
		Code:        department.Code,
		Description: department.Description,
	}})
}

// UpdateDepartment 更新部门
func (dc *DepartmentController) UpdateDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.Department
	if err := dc.db.First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department not found"})
		return
	}

	var updateData models.Department
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	department.Name = updateData.Name
	department.Code = updateData.Code
	department.Description = updateData.Description

	if err := dc.db.Save(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update department"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"department": DepartmentResponse{
		ID:          department.ID,
		Name:        department.Name,
		Code:        department.Code,
		Description: department.Description,
	}})
}

// DeleteDepartment 删除部门
func (dc *DepartmentController) DeleteDepartment(c *gin.Context) {
	id := c.Param("id")
	if err := dc.db.Delete(&models.Department{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete department"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Department deleted successfully"})
}

// NationalDepartmentResponse 国家规范科室响应结构体
type NationalDepartmentResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

// GetNationalDepartments 获取国家规范科室列表
func (dc *DepartmentController) GetNationalDepartments(c *gin.Context) {
	var departments []models.NationalDepartment
	if err := dc.db.Find(&departments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get national departments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"national_departments": departments})
}

// GetNationalDepartment 获取单个国家规范科室
func (dc *DepartmentController) GetNationalDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.NationalDepartment
	if err := dc.db.First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "National department not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"national_department": department})
}

// CreateNationalDepartment 创建国家规范科室
func (dc *DepartmentController) CreateNationalDepartment(c *gin.Context) {
	var department models.NationalDepartment
	if err := c.ShouldBindJSON(&department); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := dc.db.Create(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create national department"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"national_department": department})
}

// UpdateNationalDepartment 更新国家规范科室
func (dc *DepartmentController) UpdateNationalDepartment(c *gin.Context) {
	id := c.Param("id")
	var department models.NationalDepartment
	if err := dc.db.First(&department, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "National department not found"})
		return
	}

	var updateData models.NationalDepartment
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := dc.db.Model(&department).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update national department"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"national_department": department})
}

// DeleteNationalDepartment 删除国家规范科室
func (dc *DepartmentController) DeleteNationalDepartment(c *gin.Context) {
	id := c.Param("id")
	if err := dc.db.Delete(&models.NationalDepartment{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete national department"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "National department deleted successfully"})
}

// DepartmentMappingResponse 科室对照关系响应结构体
type DepartmentMappingResponse struct {
	ID                   uint `json:"id"`
	DepartmentID         uint `json:"department_id"`
	NationalDepartmentID uint `json:"national_department_id"`
}

// GetDepartmentMappings 获取科室对照关系列表
func (dc *DepartmentController) GetDepartmentMappings(c *gin.Context) {
	var mappings []models.DepartmentMapping
	if err := dc.db.Find(&mappings).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get department mappings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"department_mappings": mappings})
}

// CreateDepartmentMapping 创建科室对照关系
func (dc *DepartmentController) CreateDepartmentMapping(c *gin.Context) {
	var mapping models.DepartmentMapping
	if err := c.ShouldBindJSON(&mapping); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := dc.db.Create(&mapping).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create department mapping"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"department_mapping": mapping})
}

// UpdateDepartmentMapping 更新科室对照关系
func (dc *DepartmentController) UpdateDepartmentMapping(c *gin.Context) {
	id := c.Param("id")
	var mapping models.DepartmentMapping
	if err := dc.db.First(&mapping, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department mapping not found"})
		return
	}

	var updateData models.DepartmentMapping
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := dc.db.Model(&mapping).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update department mapping"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"department_mapping": mapping})
}

// DeleteDepartmentMapping 删除科室对照关系
func (dc *DepartmentController) DeleteDepartmentMapping(c *gin.Context) {
	id := c.Param("id")
	if err := dc.db.Delete(&models.DepartmentMapping{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete department mapping"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Department mapping deleted successfully"})
}
