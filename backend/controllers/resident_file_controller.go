package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// ResidentFileController 住院医师文件控制器
type ResidentFileController struct {
	db *gorm.DB
}

// NewResidentFileController 创建住院医师文件控制器实例
func NewResidentFileController(db *gorm.DB) *ResidentFileController {
	return &ResidentFileController{db: db}
}

// ResidentFileResponse 住院医师文件响应结构体
type ResidentFileResponse struct {
	ID          uint      `json:"id"`
	ResidentID  uint      `json:"resident_id"`
	FileName    string    `json:"file_name"`
	FilePath    string    `json:"file_path"`
	FileType    string    `json:"file_type"`
	FileSize    int64     `json:"file_size"`
	Description string    `json:"description"`
	UploadDate  time.Time `json:"upload_date"`
	UploadedBy  uint      `json:"uploaded_by"`
}

// GetResidentFiles 获取住院医师文件列表
func (rfc *ResidentFileController) GetResidentFiles(c *gin.Context) {
	var residentFiles []models.ResidentFile
	if err := rfc.db.Find(&residentFiles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get resident files"})
		return
	}

	var response []ResidentFileResponse
	for _, file := range residentFiles {
		response = append(response, ResidentFileResponse{
			ID:          file.ID,
			ResidentID:  file.ResidentID,
			FileName:    file.FileName,
			FilePath:    file.FilePath,
			FileType:    file.FileType,
			FileSize:    file.FileSize,
			Description: file.Description,
			UploadDate:  file.UploadDate,
			UploadedBy:  file.UploadedBy,
			
		})
	}

	c.JSON(http.StatusOK, gin.H{"resident_files": response})
}

// GetResidentFile 获取单个住院医师文件
func (rfc *ResidentFileController) GetResidentFile(c *gin.Context) {
	id := c.Param("id")
	var residentFile models.ResidentFile
	if err := rfc.db.First(&residentFile, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Resident file not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"resident_file": ResidentFileResponse{
		ID:          residentFile.ID,
		ResidentID:  residentFile.ResidentID,
		FileName:    residentFile.FileName,
		FilePath:    residentFile.FilePath,
		FileType:    residentFile.FileType,
		FileSize:    residentFile.FileSize,
		Description: residentFile.Description,
		UploadDate:  residentFile.UploadDate,
		UploadedBy:  residentFile.UploadedBy,
	}})
}

// CreateResidentFile 创建住院医师文件
func (rfc *ResidentFileController) CreateResidentFile(c *gin.Context) {
	var residentFile models.ResidentFile
	if err := c.ShouldBindJSON(&residentFile); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rfc.db.Create(&residentFile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create resident file"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"resident_file": ResidentFileResponse{
		ID:          residentFile.ID,
		ResidentID:  residentFile.ResidentID,
		FileName:    residentFile.FileName,
		FilePath:    residentFile.FilePath,
		FileType:    residentFile.FileType,
		FileSize:    residentFile.FileSize,
		Description: residentFile.Description,
		UploadDate:  residentFile.UploadDate,
		UploadedBy:  residentFile.UploadedBy,
	}})
}

// UpdateResidentFile 更新住院医师文件
func (rfc *ResidentFileController) UpdateResidentFile(c *gin.Context) {
	id := c.Param("id")
	var residentFile models.ResidentFile
	if err := rfc.db.First(&residentFile, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Resident file not found"})
		return
	}

	var updateData models.ResidentFile
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	residentFile.ResidentID = updateData.ResidentID
	residentFile.FileName = updateData.FileName
	residentFile.FilePath = updateData.FilePath
	residentFile.FileType = updateData.FileType
	residentFile.FileSize = updateData.FileSize
	residentFile.Description = updateData.Description
	residentFile.UploadedBy = updateData.UploadedBy

	if err := rfc.db.Save(&residentFile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update resident file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"resident_file": ResidentFileResponse{
		ID:          residentFile.ID,
		ResidentID:  residentFile.ResidentID,
		FileName:    residentFile.FileName,
		FilePath:    residentFile.FilePath,
		FileType:    residentFile.FileType,
		FileSize:    residentFile.FileSize,
		Description: residentFile.Description,
		UploadDate:  residentFile.UploadDate,
		UploadedBy:  residentFile.UploadedBy,
	}})
}

// DeleteResidentFile 删除住院医师文件
func (rfc *ResidentFileController) DeleteResidentFile(c *gin.Context) {
	id := c.Param("id")
	if err := rfc.db.Delete(&models.ResidentFile{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete resident file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Resident file deleted successfully"})
}

// UploadFile 上传文件
func (rfc *ResidentFileController) UploadFile(c *gin.Context) {
	// 简单实现，实际应该处理文件上传逻辑
	var request struct {
		ResidentID  uint   `json:"resident_id" binding:"required"`
		FileName    string `json:"file_name" binding:"required"`
		FileType    string `json:"file_type" binding:"required"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 这里应该实际处理文件上传，现在只是模拟
	file := models.ResidentFile{
		ResidentID:  request.ResidentID,
		FileName:    request.FileName,
		FilePath:    "/uploads/" + request.FileName,
		FileType:    request.FileType,
		FileSize:    0, // 实际应该获取文件大小
		Description: request.Description,
		UploadDate:  time.Now(),
		UploadedBy:  1, // 应该从用户会话中获取
	}

	if err := rfc.db.Create(&file).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file information"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":       "File uploaded successfully",
		"resident_file": file,
	})
}

// DownloadFile 下载文件
func (rfc *ResidentFileController) DownloadFile(c *gin.Context) {
	id := c.Param("id")
	var residentFile models.ResidentFile
	if err := rfc.db.First(&residentFile, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Resident file not found"})
		return
	}

	// 简单实现，实际应该处理文件下载逻辑
	c.JSON(http.StatusOK, gin.H{
		"message":       "File ready for download",
		"resident_file": residentFile,
		"download_url":  "/api/files/download/" + id,
	})
}

// BatchUploadFiles 批量上传文件
func (rfc *ResidentFileController) BatchUploadFiles(c *gin.Context) {
	// 简单实现，实际应该处理批量文件上传逻辑
	var request struct {
		ResidentID uint `json:"resident_id" binding:"required"`
		Files      []struct {
			FileName    string `json:"file_name" binding:"required"`
			FileType    string `json:"file_type" binding:"required"`
			Description string `json:"description"`
		}
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 批量保存文件信息
	successCount := 0
	for _, fileData := range request.Files {
		file := models.ResidentFile{
			ResidentID:  request.ResidentID,
			FileName:    fileData.FileName,
			FilePath:    "/uploads/" + fileData.FileName,
			FileType:    fileData.FileType,
			FileSize:    0,
			Description: fileData.Description,
			UploadDate:  time.Now(),
			UploadedBy:  1,
		}

		if err := rfc.db.Create(&file).Error; err == nil {
			successCount++
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Batch file upload completed",
		"success_count": successCount,
		"total_count":   len(request.Files),
	})
}

// DeleteFiles 批量删除文件
func (rfc *ResidentFileController) DeleteFiles(c *gin.Context) {
	var request struct {
		FileIDs []uint `json:"file_ids" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := rfc.db.Delete(&models.ResidentFile{}, request.FileIDs)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Files deleted successfully",
		"deleted_count": result.RowsAffected,
	})
}

// GetResidentFilesByID 根据住院医师ID获取文件列表
func (rfc *ResidentFileController) GetResidentFilesByID(c *gin.Context) {
	residentID := c.Param("id")
	var residentFiles []models.ResidentFile

	if err := rfc.db.Where("resident_id = ?", residentID).Find(&residentFiles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get resident files"})
		return
	}

	var response []ResidentFileResponse
	for _, file := range residentFiles {
		response = append(response, ResidentFileResponse{
			ID:          file.ID,
			ResidentID:  file.ResidentID,
			FileName:    file.FileName,
			FilePath:    file.FilePath,
			FileType:    file.FileType,
			FileSize:    file.FileSize,
			Description: file.Description,
			UploadDate:  file.UploadDate,
			UploadedBy:  file.UploadedBy,
		})
	}

	c.JSON(http.StatusOK, gin.H{"resident_files": response})
}

// ExportResidentFile 导出规培档案
func (rfc *ResidentFileController) ExportResidentFile(c *gin.Context) {
	residentID := c.Param("id")

	// 检查参数
	if residentID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Resident ID is required"})
		return
	}

	// 查询规培档案数据
	var residentFiles []models.ResidentFile
	if err := rfc.db.Where("resident_id = ?", residentID).Find(&residentFiles).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Resident files not found"})
		return
	}

	// 这里可以添加文件导出逻辑，比如生成PDF、Excel等格式
	// 当前实现简单返回数据
	response := gin.H{
		"message":       "Resident files exported successfully",
		"resident_id":   residentID,
		"file_count":    len(residentFiles),
		"export_format": "json",
		"export_time":   time.Now(),
	}

	c.JSON(http.StatusOK, response)
}
