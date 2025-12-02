package controllers

import (
	"github.com/gin-gonic/gin"
)

// TemplateController 模板控制器，处理HTML页面渲染
type TemplateController struct{}

// NewTemplateController 创建模板控制器实例
func NewTemplateController() *TemplateController {
	return &TemplateController{}
}

// RenderTemplate 渲染模板的通用方法
func (tc *TemplateController) RenderTemplate(c *gin.Context, templateName, title string, data map[string]interface{}) {
	// 如果data为nil，初始化一个空的map
	if data == nil {
		data = make(map[string]interface{})
	}

	// 设置标题
	data["title"] = title

	// 尝试从上下文获取用户信息
	if currentUser, exists := c.Get("currentUser"); exists {
		data["currentUser"] = currentUser
		// 添加单独的Username变量以兼容模板
		if userMap, ok := currentUser.(gin.H); ok {
			if username, exists := userMap["username"]; exists {
				data["Username"] = username
			}
		}
	} else {
		// 默认用户信息
		defaultUser := gin.H{"name": "管理员", "username": "admin"}
		data["currentUser"] = defaultUser
		data["Username"] = defaultUser["username"]
	}

	// 根据模板路径确定使用哪个布局模板
	var layout string
	if templateName[:6] == "admin/" {
		// 管理端页面使用admin布局
		layout = "admin/layouts/main.html"
	} else if templateName[:7] == "mobile/" {
		// 移动端页面可以使用mobile布局（如果存在）
		layout = "mobile/layouts/main.html"
	} else {
		// 默认使用admin布局
		layout = "admin/layouts/main.html"
	}

	// 渲染模板时指定布局
	c.HTML(200, layout, data)
}

// RedirectToLogin 重定向到登录页面
func (tc *TemplateController) RedirectToLogin(c *gin.Context, isMobile bool) {
	if isMobile {
		c.Redirect(302, "/mobile/login")
	} else {
		c.Redirect(302, "/admin/login")
	}
}

// Logout 处理登出逻辑
func (tc *TemplateController) Logout(c *gin.Context) {
	// 在实际应用中，这里应该处理token的失效逻辑
	// 对于JWT，通常在客户端删除token即可

	// 重定向到登录页面
	isMobile := c.Request.URL.Path == "/mobile/logout"
	tc.RedirectToLogin(c, isMobile)
}
