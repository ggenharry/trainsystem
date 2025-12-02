package controllers

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/backend/config"
	"github.com/backend/models"
)

// UserController 用户控制器
type UserController struct {
	db *gorm.DB
}

// NewUserController 创建用户控制器实例
func NewUserController(db *gorm.DB) *UserController {
	return &UserController{db: db}
}

// LoginRequest 登录请求结构体
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest 注册请求结构体
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	Name     string `json:"name" binding:"omitempty"`
	Email    string `json:"email" binding:"required,email"`
	RoleID   uint   `json:"role_id" binding:"omitempty"`
}

// UserResponse 用户响应结构体
type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Gender    string    `json:"gender"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	RoleID    uint      `json:"role_id"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Login 登录
func (uc *UserController) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找用户
	var user models.User
	if err := uc.db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password"})
		return
	}

	// 检查用户状态
	if user.Status != "active" {
		c.JSON(http.StatusForbidden, gin.H{"error": "User account is locked or inactive"})
		return
	}

	// 生成JWT令牌
	cfg, _ := config.LoadConfig()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID":   user.ID,
		"username": user.Username,
		"roleID":   user.RoleID,
		"exp":      time.Now().Add(time.Hour * 24 * 7).Unix(), // 7天过期
	})

	tokenString, err := token.SignedString([]byte(cfg.JWTSecret))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": tokenString,
		"user": UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Name:      user.Name,
			Gender:    user.Gender,
			Phone:     user.Phone,
			Email:     user.Email,
			RoleID:    user.RoleID,
			Status:    user.Status,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	})
}

// Register 注册
func (uc *UserController) Register(c *gin.Context) {
	var req RegisterRequest

	// 检查Content-Type是否为application/json
	contentType := c.GetHeader("Content-Type")
	if contentType != "application/json" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":    "不支持的Content-Type，请使用application/json",
			"received": contentType,
		})
		return
	}

	// 尝试绑定JSON参数
	if err := c.ShouldBindJSON(&req); err != nil {
		// 记录详细的错误信息到控制台（开发环境）
		fmt.Printf("注册请求绑定错误: %v\n", err)

		// 提供更详细的错误信息，区分必填字段缺失和格式错误
		var errorMsg string
		if err.Error() == "Key: 'RegisterRequest.Username' Error:Field validation for 'Username' failed on the 'required' tag" {
			errorMsg = "用户名不能为空"
		} else if err.Error() == "Key: 'RegisterRequest.Password' Error:Field validation for 'Password' failed on the 'required' tag" {
			errorMsg = "密码不能为空"
		} else if err.Error() == "Key: 'RegisterRequest.Email' Error:Field validation for 'Email' failed on the 'required' tag" {
			errorMsg = "邮箱不能为空"
		} else if err.Error() == "Key: 'RegisterRequest.Email' Error:Field validation for 'Email' failed on the 'email' tag" {
			errorMsg = "邮箱格式不正确"
		} else if err.Error() == "EOF" {
			errorMsg = "请求体为空，请提供有效的注册信息"
		} else if err.Error() == "invalid character '\\x00' looking for beginning of value" {
			errorMsg = "无效的JSON格式"
		} else {
			errorMsg = "请求参数错误: " + err.Error()
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": errorMsg,
			"code":  "VALIDATION_ERROR",
		})
		return
	}

	// 验证密码长度
	if len(req.Password) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "密码长度不能少于6位",
			"code":  "PASSWORD_TOO_SHORT",
		})
		return
	}

	// 检查用户名是否已存在
	var existingUser models.User
	if err := uc.db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "用户名已存在"})
		return
	}

	// 检查邮箱是否已存在
	if err := uc.db.Where("email = ?", req.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "邮箱已被注册"})
		return
	}

	// 哈希密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	// 设置默认角色ID - 首先尝试查找是否有学员角色
	roleID := req.RoleID
	if roleID == 0 {
		// 尝试查找学员角色
		var role models.Role
		// 先尝试按名称查找
		if err := uc.db.Where("name = ?", "学员").Or("name = ?", "student").First(&role).Error; err == nil {
			roleID = role.ID
		} else {
			// 如果没有找到学员角色，尝试使用ID为1的角色（通常是管理员）
			if err := uc.db.First(&role, 1).Error; err == nil {
				roleID = 1
			} else {
				// 如果都找不到，创建一个默认的学员角色
				role = models.Role{
					Name:        "学员",
					Description: "默认学员角色",
					Permissions: "[]",
				}
				if err := uc.db.Create(&role).Error; err == nil {
					roleID = role.ID
				} else {
					// 如果创建角色也失败，使用1作为默认值（系统会在后续处理）
					roleID = 1
				}
			}
		}
	}

	// 设置默认用户名
	name := req.Name
	if name == "" {
		name = req.Username // 如果没有提供姓名，使用用户名作为姓名
	}

	// 创建用户
	user := models.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Name:     name,
		Email:    req.Email,
		RoleID:   roleID,
		Status:   "active",
	}

	// 使用事务创建用户，确保数据一致性
	err = uc.db.Transaction(func(tx *gorm.DB) error {
		// 如果角色不存在，先创建一个基本角色
		var role models.Role
		if err := tx.First(&role, roleID).Error; err != nil {
			// 创建一个默认角色
			role = models.Role{
				ID:          roleID,
				Name:        "默认角色",
				Description: "系统默认创建的角色",
				Permissions: "[]",
			}
			if err := tx.Create(&role).Error; err != nil {
				return err
			}
		}

		// 现在创建用户
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "用户创建失败: " + err.Error(),
			"role_id": roleID,
		})
		return
	}

	// 返回成功响应，不返回用户ID等敏感信息
	c.JSON(http.StatusCreated, gin.H{
		"message": "注册成功",
		"user": UserResponse{
			Username: user.Username,
			Name:     user.Name,
			Email:    user.Email,
			RoleID:   user.RoleID,
			Status:   user.Status,
		},
	})
}

// GetUsers 获取用户列表（添加分页支持）
func (uc *UserController) GetUsers(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	// 参数校验
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	// 计算偏移量
	offset := (page - 1) * pageSize

	// 查询用户总数
	var total int64
	if err := uc.db.Model(&models.User{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get users count"})
		return
	}

	// 分页查询用户数据
	var users []models.User
	if err := uc.db.Offset(offset).Limit(pageSize).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get users"})
		return
	}

	var response []UserResponse
	for _, user := range users {
		response = append(response, UserResponse{
			ID:        user.ID,
			Username:  user.Username,
			Name:      user.Name,
			Gender:    user.Gender,
			Phone:     user.Phone,
			Email:     user.Email,
			RoleID:    user.RoleID,
			Status:    user.Status,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	// 返回分页结果
	c.JSON(http.StatusOK, gin.H{
		"users":       response,
		"total":       total,
		"page":        page,
		"page_size":   pageSize,
		"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
	})
}

// GetUser 获取单个用户
func (uc *UserController) GetUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := uc.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Gender:    user.Gender,
		Phone:     user.Phone,
		Email:     user.Email,
		RoleID:    user.RoleID,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}})
}

// CreateUser 创建用户
func (uc *UserController) CreateUser(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 哈希密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}
	user.Password = string(hashedPassword)

	if err := uc.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"user": UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Gender:    user.Gender,
		Phone:     user.Phone,
		Email:     user.Email,
		RoleID:    user.RoleID,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}})
}

// UpdateUser 更新用户
func (uc *UserController) UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := uc.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	var updateData models.User
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新用户信息
	if updateData.Password != "" {
		// 哈希新密码
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(updateData.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}
		user.Password = string(hashedPassword)
	}

	user.Username = updateData.Username
	user.Name = updateData.Name
	user.Gender = updateData.Gender
	user.Phone = updateData.Phone
	user.Email = updateData.Email
	user.RoleID = updateData.RoleID

	if err := uc.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Name:      user.Name,
		Gender:    user.Gender,
		Phone:     user.Phone,
		Email:     user.Email,
		RoleID:    user.RoleID,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}})
}

// DeleteUser 删除用户
func (uc *UserController) DeleteUser(c *gin.Context) {
	id := c.Param("id")
	if err := uc.db.Delete(&models.User{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
}

// BatchImportUsers 批量导入用户
func (uc *UserController) BatchImportUsers(c *gin.Context) {
	// 实现批量导入用户功能
	c.JSON(http.StatusOK, gin.H{"message": "Batch import users not implemented yet"})
}

// LockUser 锁定用户
func (uc *UserController) LockUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := uc.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Status = "locked"
	if err := uc.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to lock user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User locked successfully"})
}

// UnlockUser 解锁用户
func (uc *UserController) UnlockUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	if err := uc.db.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Status = "active"
	if err := uc.db.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlock user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User unlocked successfully"})
}
