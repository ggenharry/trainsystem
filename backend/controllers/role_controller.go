package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/models"
)

// RoleController 角色控制器
type RoleController struct {
	db *gorm.DB
}

// NewRoleController 创建角色控制器实例
func NewRoleController(db *gorm.DB) *RoleController {
	return &RoleController{db: db}
}

// RoleResponse 角色响应结构体
type RoleResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Permissions string `json:"permissions"`
}

// GetRoles 获取角色列表
func (rc *RoleController) GetRoles(c *gin.Context) {
	var roles []models.Role
	if err := rc.db.Find(&roles).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get roles"})
		return
	}

	var response []RoleResponse
	for _, role := range roles {
		response = append(response, RoleResponse{
			ID:          role.ID,
			Name:        role.Name,
			Description: role.Description,
			Permissions: role.Permissions,
		})
	}

	c.JSON(http.StatusOK, gin.H{"roles": response})
}

// GetRole 获取单个角色
func (rc *RoleController) GetRole(c *gin.Context) {
	id := c.Param("id")
	var role models.Role
	if err := rc.db.First(&role, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"role": RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
	}})
}

// CreateRole 创建角色
func (rc *RoleController) CreateRole(c *gin.Context) {
	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rc.db.Create(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create role"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"role": RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
	}})
}

// UpdateRole 更新角色
func (rc *RoleController) UpdateRole(c *gin.Context) {
	id := c.Param("id")
	var role models.Role
	if err := rc.db.First(&role, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	var updateData models.Role
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	role.Name = updateData.Name
	role.Description = updateData.Description
	role.Permissions = updateData.Permissions

	if err := rc.db.Save(&role).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"role": RoleResponse{
		ID:          role.ID,
		Name:        role.Name,
		Description: role.Description,
		Permissions: role.Permissions,
	}})
}

// DeleteRole 删除角色
func (rc *RoleController) DeleteRole(c *gin.Context) {
	id := c.Param("id")
	if err := rc.db.Delete(&models.Role{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete role"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Role deleted successfully"})
}

// RolePermissionResponse 角色权限响应结构体
type RolePermissionResponse struct {
	RoleID      uint     `json:"role_id"`
	RoleName    string   `json:"role_name"`
	Permissions []string `json:"permissions"`
}

// GetRolePermissions 获取角色权限
func (rc *RoleController) GetRolePermissions(c *gin.Context) {
	roleID := c.Param("id")

	// 查询角色信息
	var role models.Role
	if err := rc.db.First(&role, roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	// 查询角色权限关联表
	var rolePermissions []models.RolePermission
	if err := rc.db.Where("role_id = ?", roleID).Find(&rolePermissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get role permissions"})
		return
	}

	// 提取权限ID
	var permissionIDs []uint
	for _, rp := range rolePermissions {
		permissionIDs = append(permissionIDs, rp.PermissionID)
	}

	// 查询权限信息
	var permissions []models.Permission
	if len(permissionIDs) > 0 {
		if err := rc.db.Where("id IN ?", permissionIDs).Find(&permissions).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get permissions"})
			return
		}
	}

	// 构建权限列表
	var permissionNames []string
	for _, p := range permissions {
		permissionNames = append(permissionNames, p.Name)
	}

	c.JSON(http.StatusOK, gin.H{
		"role_permissions": RolePermissionResponse{
			RoleID:      role.ID,
			RoleName:    role.Name,
			Permissions: permissionNames,
		},
	})
}

// UpdateRolePermissions 更新角色权限
func (rc *RoleController) UpdateRolePermissions(c *gin.Context) {
	roleID := c.Param("id")

	// 查询角色是否存在
	var role models.Role
	if err := rc.db.First(&role, roleID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Role not found"})
		return
	}

	// 解析请求数据
	var request struct {
		PermissionIDs []uint `json:"permission_ids"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 开启事务
	tx := rc.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 删除现有权限
	if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete existing permissions"})
		return
	}

	// 添加新权限
	for _, permID := range request.PermissionIDs {
		rolePermission := models.RolePermission{
			RoleID:       role.ID,
			PermissionID: permID,
		}
		if err := tx.Create(&rolePermission).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add permission"})
			return
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update role permissions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":          "Role permissions updated successfully",
		"role_id":          role.ID,
		"permission_count": len(request.PermissionIDs),
	})
}

// GetAllPermissions 获取所有权限列表
func (rc *RoleController) GetAllPermissions(c *gin.Context) {
	var permissions []models.Permission
	if err := rc.db.Find(&permissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get permissions"})
		return
	}

	var response []gin.H
	for _, p := range permissions {
		response = append(response, gin.H{
			"id":          p.ID,
			"name":        p.Name,
			"description": p.Description,
			"module":      p.Module,
		})
	}

	c.JSON(http.StatusOK, gin.H{"permissions": response})
}

// CreatePermission 创建权限
func (rc *RoleController) CreatePermission(c *gin.Context) {
	var permission models.Permission
	if err := c.ShouldBindJSON(&permission); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := rc.db.Create(&permission).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create permission"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"permission": gin.H{
			"id":          permission.ID,
			"name":        permission.Name,
			"description": permission.Description,
			"module":      permission.Module,
		},
	})
}
