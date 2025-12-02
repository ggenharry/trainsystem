package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"

	"github.com/backend/config"
)

// Auth 认证中间件，区分处理API请求和HTML页面请求
func Auth() gin.HandlerFunc {
	// 配置只加载一次，而不是每次请求都加载
	cfg, _ := config.LoadConfig()
	jwtSecret := []byte(cfg.JWTSecret) // 预计算JWT密钥，避免重复转换
	return func(c *gin.Context) {

		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")

		// 检查是否是HTML页面请求
		isHTMLRequest := strings.Contains(c.Request.Header.Get("Accept"), "text/html")

		// 获取当前请求路径，确定是管理端还是移动端
		path := c.Request.URL.Path
		isAdminPath := strings.HasPrefix(path, "/admin/")
		isMobilePath := strings.HasPrefix(path, "/mobile/")

		// 开发环境下，为了方便测试，当没有认证信息时自动模拟登录
		// 简化判断逻辑，只要是开发环境且没有认证信息就自动登录
		if authHeader == "" && cfg.Environment == "development" {
			// 模拟用户信息
			userInfo := gin.H{
				"userID":   "1",
				"username": "admin",
				"roleID":   "1",
				"name":     "管理员",
			}
			// 设置用户信息到上下文
			c.Set("userID", userInfo["userID"])
			c.Set("roleID", userInfo["roleID"])
			c.Set("username", userInfo["username"])
			c.Set("currentUser", userInfo)
			c.Next()
			return
		}

		if authHeader == "" {
			if isHTMLRequest {
				// HTML请求，重定向到登录页
				if isAdminPath {
					c.Redirect(http.StatusFound, "/admin/login")
				} else if isMobilePath {
					c.Redirect(http.StatusFound, "/mobile/login")
				} else {
					c.Redirect(http.StatusFound, "/admin/login")
				}
				c.Abort()
				return
			}
			// API请求，返回JSON错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header is required"})
			c.Abort()
			return
		}

		// 检查Authorization头格式
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			if isHTMLRequest {
				// HTML请求，重定向到登录页
				if isAdminPath {
					c.Redirect(http.StatusFound, "/admin/login")
				} else if isMobilePath {
					c.Redirect(http.StatusFound, "/mobile/login")
				} else {
					c.Redirect(http.StatusFound, "/admin/login")
				}
				c.Abort()
				return
			}
			// API请求，返回JSON错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			c.Abort()
			return
		}

		// 解析JWT令牌

		tokenString := parts[1]
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// 验证签名算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil // 使用预计算的JWT密钥
		})

		if err != nil || !token.Valid {
			if isHTMLRequest {
				// HTML请求，重定向到登录页
				if isAdminPath {
					c.Redirect(http.StatusFound, "/admin/login")
				} else if isMobilePath {
					c.Redirect(http.StatusFound, "/mobile/login")
				} else {
					c.Redirect(http.StatusFound, "/admin/login")
				}
				c.Abort()
				return
			}
			// API请求，返回JSON错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// 从令牌中获取用户信息
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			c.Set("userID", claims["userID"])
			c.Set("roleID", claims["roleID"])
			c.Set("username", claims["username"])
			// 设置用户信息到上下文，供模板使用
			c.Set("currentUser", gin.H{
				"userID":   claims["userID"],
				"username": claims["username"],
				"roleID":   claims["roleID"],
			})
		}

		c.Next()
	}
}
