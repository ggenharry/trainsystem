package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/backend/api"
	"github.com/backend/config"
	"github.com/backend/middleware"
	"github.com/backend/models"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 尝试连接数据库，如果数据库不存在则创建
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Printf("Database may not exist, trying to create it: %v", err)

		// 解析数据库URL，提取连接参数
		// 这里我们使用postgres用户连接到postgres数据库来创建新数据库
		connStr := "host=localhost user=postgres password=123456 dbname=postgres port=5432 sslmode=disable"
		postgresDB, err := gorm.Open(postgres.Open(connStr), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to PostgreSQL server: %v", err)
		}

		// 创建数据库
		log.Println("Creating database 'residency_training'...")
		if err := postgresDB.Exec("CREATE DATABASE residency_training").Error; err != nil {
			log.Fatalf("Failed to create database: %v", err)
		}
		log.Println("Database created successfully")

		// 重新连接到新创建的数据库
		db, err = gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
		if err != nil {
			log.Fatalf("Failed to connect to new database: %v", err)
		}
	}

	// 自动迁移数据库模型
	err = db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.RolePermission{},
		&models.Department{},
		&models.NationalDepartment{},
		&models.DepartmentMapping{},
		&models.Base{},
		&models.SpecialtyBase{},
		&models.RotationTemplate{},
		&models.RotationPlan{},
		&models.RotationSchedule{},
		&models.RotationRecord{},
		&models.DepartmentTask{},
		&models.TeachingActivity{},
		&models.EvaluationTemplate{},
		&models.EvaluationForm{},
		&models.ResidentFile{},
	)
	if err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 设置Gin模式
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建Gin引擎
	r := gin.Default()

	// 获取当前工作目录（最可靠的方法）
	currentDir, err := os.Getwd()
	if err != nil {
		log.Printf("Warning: Could not get current working directory: %v", err)
		currentDir = "."
	}
	log.Printf("Current working directory: %s", currentDir)

	// 设置静态文件服务 - 直接使用相对于当前工作目录的路径
	staticPath := filepath.Join(currentDir, "..", "static")
	log.Printf("Trying to serve static files from: %s", staticPath)
	if _, err := os.Stat(staticPath); err != nil {
		log.Printf("Warning: Static directory not found at %s: %v", staticPath, err)
		// 尝试直接使用相对路径
		staticPath = "../static"
		log.Printf("Falling back to static path: %s", staticPath)
	}
	r.Static("/static", staticPath)

	// 设置模板路径
	templatePath := filepath.Join(currentDir, "..", "templates", "**", "*.html")
	templatesDir := filepath.Join(currentDir, "..", "templates")
	log.Printf("Trying to load templates from: %s", templatePath)

	// 检查templates目录是否存在
	if _, err := os.Stat(templatesDir); err != nil {
		log.Printf("Warning: Templates directory not found at %s: %v", templatesDir, err)
		// 尝试直接使用相对路径
		templatePath = "../templates/**/*.html"
		log.Printf("Falling back to template path: %s", templatePath)
	} else {
		log.Printf("Templates directory exists: %s", templatesDir)
		// 列出templates目录下的文件，以验证路径正确性
		files, err := filepath.Glob(filepath.Join(templatesDir, "**", "*.html"))
		if err != nil {
			log.Printf("Warning: Failed to list template files: %v", err)
		} else if len(files) > 0 {
			displayCount := int(math.Min(float64(3), float64(len(files))))
			log.Printf("Found %d template files, first few: %v", len(files), files[:displayCount])
		} else {
			log.Printf("Warning: No template files found in %s", templatesDir)
		}
	}
	log.Printf("Loading templates from: %s", templatePath)

	// 添加自定义模板函数
	funcMap := template.FuncMap{
		"formatDateTime": func(dateTime interface{}) string {
			// 处理时间格式转换
			if t, ok := dateTime.(time.Time); ok {
				return t.Format("2006-01-02 15:04:05")
			}
			return fmt.Sprintf("%v", dateTime)
		},
		"formatDate": func(date interface{}) string {
			// 处理日期格式转换
			if t, ok := date.(time.Time); ok {
				return t.Format("2006-01-02")
			}
			return fmt.Sprintf("%v", date)
		},
		"substr": func(s string, start int, length int) string {
			if start < 0 {
				start = 0
			}
			if start >= len(s) {
				return ""
			}
			end := start + length
			if end > len(s) {
				end = len(s)
			}
			return s[start:end]
		},
	}

	// 手动加载模板并设置正确的模板名称（包含子目录路径）
	templates, err := filepath.Glob(templatePath)
	if err != nil {
		log.Printf("Error finding template files: %v", err)
	} else {
		log.Printf("Found %d template files to load", len(templates))
		// 创建一个空的模板集合，添加自定义函数
		tmpl := template.New("").Funcs(funcMap)
		var loadedTemplates []string

		// 特别处理layouts目录下的模板，确保它们优先加载
		layoutsDir := filepath.Join(templatesDir, "admin", "layouts")
		if _, err := os.Stat(layoutsDir); err == nil {
			log.Printf("Checking for layouts templates in: %s", layoutsDir)
			// 查找layouts目录下的所有HTML文件
			layoutsGlob := filepath.Join(layoutsDir, "*.html")
			layoutFiles, err := filepath.Glob(layoutsGlob)
			if err == nil && len(layoutFiles) > 0 {
				log.Printf("Found %d layout template files", len(layoutFiles))
				for _, layoutFile := range layoutFiles {
					// 计算相对路径作为模板名称
					relPath, err := filepath.Rel(templatesDir, layoutFile)
					if err != nil {
						log.Printf("Error calculating relative path for layout %s: %v", layoutFile, err)
						continue
					}
					// 在Windows上，将\替换为/以符合HTML模板路径约定
					relPath = strings.ReplaceAll(relPath, "\\", "/")

					log.Printf("Loading layout template: %s as %s", layoutFile, relPath)
					// 读取布局模板内容
					content, err := os.ReadFile(layoutFile)
					if err != nil {
						log.Printf("Error reading layout template %s: %v", layoutFile, err)
						continue
					}

					// 使用正确的相对路径名称创建和解析模板
					_, err = tmpl.New(relPath).Parse(string(content))
					if err != nil {
						log.Printf("Error parsing layout template %s as %s: %v", layoutFile, relPath, err)
					} else {
						loadedTemplates = append(loadedTemplates, relPath)
						log.Printf("Successfully registered layout template: %s", relPath)
					}
				}
			}
		} else {
			log.Printf("Layouts directory not found: %s, will try to find in main file list", layoutsDir)
		}

		// 处理所有模板文件，包括users子目录模板
		for _, file := range templates {
			// 跳过已经加载的布局模板
			if strings.Contains(file, "admin/layouts/") {
				continue
			}

			// 计算相对路径作为模板名称
			relPath, err := filepath.Rel(templatesDir, file)
			if err != nil {
				log.Printf("Error calculating relative path for %s: %v", file, err)
				continue
			}
			// 在Windows上，将\替换为/以符合HTML模板路径约定
			relPath = strings.ReplaceAll(relPath, "\\", "/")

			// 读取模板内容
			content, err := os.ReadFile(file)
			if err != nil {
				log.Printf("Error reading template %s: %v", file, err)
				continue
			}

			// 检查是否是users子目录模板
			if strings.Contains(file, "users/") {
				log.Printf("Loading users template: %s as %s", file, relPath)
				_, err := tmpl.New(relPath).Parse(string(content))
				if err != nil {
					log.Printf("Error parsing users template %s: %v", file, err)
					continue
				}
				loadedTemplates = append(loadedTemplates, relPath)
				log.Printf("Successfully registered users template: %s", relPath)
			} else {
				// 普通模板处理
				log.Printf("Loading template: %s as %s", file, relPath)
				_, err := tmpl.New(relPath).Parse(string(content))
				if err != nil {
					log.Printf("Error parsing template %s: %v", file, err)
					continue
				}
				loadedTemplates = append(loadedTemplates, relPath)
				log.Printf("Successfully registered template: %s", relPath)
			}
		}

		// 额外确保users子目录下的模板也被加载
		usersTemplates, err := filepath.Glob(filepath.Join(templatesDir, "**", "users", "*.html"))
		if err == nil {
			for _, tmplFile := range usersTemplates {
				// 检查是否已经加载过
				alreadyLoaded := false
				for _, loaded := range loadedTemplates {
					relPath := strings.ReplaceAll(filepath.Join(templatesDir, loaded), "\\", "/")
					if relPath == tmplFile {
						alreadyLoaded = true
						break
					}
				}

				if !alreadyLoaded {
					relPath, err := filepath.Rel(templatesDir, tmplFile)
					if err != nil {
						log.Printf("Error calculating relative path for users template %s: %v", tmplFile, err)
						continue
					}
					relPath = strings.ReplaceAll(relPath, "\\", "/")

					log.Printf("Loading users template: %s as %s", tmplFile, relPath)

					content, err := os.ReadFile(tmplFile)
					if err != nil {
						log.Printf("Error reading users template file %s: %v", tmplFile, err)
						continue
					}

					_, err = tmpl.New(relPath).Parse(string(content))
					if err != nil {
						log.Printf("Error parsing users template %s as %s: %v", tmplFile, relPath, err)
					} else {
						loadedTemplates = append(loadedTemplates, relPath)
						log.Printf("Successfully registered users template: %s", relPath)
					}
				}
			}
		}

		if len(loadedTemplates) > 0 {
			// 将加载的模板设置到Gin引擎
			r.SetHTMLTemplate(tmpl)
			log.Printf("Successfully loaded %d templates with proper paths", len(loadedTemplates))
			// 打印所有加载的模板名称，便于调试
			log.Printf("Loaded template names: %v", loadedTemplates)
			// 获取并打印模板集合中的所有模板名称
			templateNames := tmpl.Templates()
			log.Printf("Registered template names in template set: %d templates", len(templateNames))
			for i, t := range templateNames {
				log.Printf("Template %d: %s", i+1, t.Name())
			}
			// 确保模板继承关系正确，添加额外的日志记录
			log.Printf("Template loading complete. Templates are ready for use with correct inheritance paths.")
		} else {
			log.Printf("Warning: No templates were successfully loaded")
			// 作为备用方案，尝试直接加载
			r.LoadHTMLGlob(templatePath)
			log.Printf("Attempted fallback template loading")
		}
	}

	// 处理/@vite/client请求，避免404错误
	r.GET("/@vite/client", func(c *gin.Context) {
		c.Header("Content-Type", "application/javascript")
		c.String(http.StatusOK, "// Vite client polyfill for backend")
	})

	// 添加中间件
	r.Use(middleware.CORS())

	// 添加缓存中间件，主要针对统计API和高频访问接口
	// 初始化缓存，设置默认缓存过期时间为5分钟
	cacheMiddleware := middleware.NewCacheMiddleware(5 * time.Minute)
	// 为统计API添加缓存
	r.Use(func(c *gin.Context) {
		// 只对统计相关的API和GET请求应用缓存
		if strings.Contains(c.Request.URL.Path, "/api/statistics") && c.Request.Method == "GET" {
			cacheMiddleware.ServeHTTP(c)
		} else {
			c.Next()
		}
	})

	// 初始化API路由
	api.SetupRoutes(r, db)

	// 启动服务器
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	if err := r.Run(fmt.Sprintf(":%s", port)); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
