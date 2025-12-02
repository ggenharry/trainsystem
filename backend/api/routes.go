package api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/backend/controllers"
	"github.com/backend/middleware"
)

// SetupRoutes 设置API路由
func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	// 初始化控制器
	userController := controllers.NewUserController(db)
	roleController := controllers.NewRoleController(db)
	departmentController := controllers.NewDepartmentController(db)
	baseController := controllers.NewBaseController(db)
	rotationController := controllers.NewRotationController(db)
	taskActivityController := controllers.NewTaskActivityController(db)
	evaluationController := controllers.NewEvaluationController(db)
	residentFileController := controllers.NewResidentFileController(db)
	statisticsController := controllers.NewStatisticsController(db)
	templateController := controllers.NewTemplateController()

	// 公共路由
	public := r.Group("/api/v1")
	{
		// 登录
		public.POST("/login", userController.Login)
		// 注册
		public.POST("/register", userController.Register)
	}

	// 受保护路由
	protected := r.Group("/api/v1")
	protected.Use(middleware.Auth())
	{
		// 人员管理
		users := protected.Group("/users")
		{
			users.GET("", userController.GetUsers)
			users.GET("/:id", userController.GetUser)
			users.POST("", userController.CreateUser)
			users.PUT("/:id", userController.UpdateUser)
			users.DELETE("/:id", userController.DeleteUser)
			users.POST("/batch", userController.BatchImportUsers)
			users.PUT("/:id/lock", userController.LockUser)
			users.PUT("/:id/unlock", userController.UnlockUser)
		}

		// 角色管理
		roles := protected.Group("/roles")
		{
			roles.GET("", roleController.GetRoles)
			roles.GET("/:id", roleController.GetRole)
			roles.POST("", roleController.CreateRole)
			roles.PUT("/:id", roleController.UpdateRole)
			roles.DELETE("/:id", roleController.DeleteRole)
		}

		// 科室管理
		departments := protected.Group("/departments")
		{
			departments.GET("", departmentController.GetDepartments)
			departments.GET("/:id", departmentController.GetDepartment)
			departments.POST("", departmentController.CreateDepartment)
			departments.PUT("/:id", departmentController.UpdateDepartment)
			departments.DELETE("/:id", departmentController.DeleteDepartment)
		}

		// 国家规范科室管理
		nationalDepartments := protected.Group("/national-departments")
		{
			nationalDepartments.GET("", departmentController.GetNationalDepartments)
			nationalDepartments.GET("/:id", departmentController.GetNationalDepartment)
			nationalDepartments.POST("", departmentController.CreateNationalDepartment)
			nationalDepartments.PUT("/:id", departmentController.UpdateNationalDepartment)
			nationalDepartments.DELETE("/:id", departmentController.DeleteNationalDepartment)
		}

		// 科室对照关系管理
		departmentMappings := protected.Group("/department-mappings")
		{
			departmentMappings.GET("", departmentController.GetDepartmentMappings)
			departmentMappings.POST("", departmentController.CreateDepartmentMapping)
			departmentMappings.PUT("/:id", departmentController.UpdateDepartmentMapping)
			departmentMappings.DELETE("/:id", departmentController.DeleteDepartmentMapping)
		}

		// 规培基地管理
		bases := protected.Group("/bases")
		{
			bases.GET("", baseController.GetBases)
			bases.GET("/:id", baseController.GetBase)
			bases.POST("", baseController.CreateBase)
			bases.PUT("/:id", baseController.UpdateBase)
			bases.DELETE("/:id", baseController.DeleteBase)
		}

		// 专业基地管理
		specialtyBases := protected.Group("/specialty-bases")
		{
			specialtyBases.GET("", baseController.GetSpecialtyBases)
			specialtyBases.GET("/:id", baseController.GetSpecialtyBase)
			specialtyBases.POST("", baseController.CreateSpecialtyBase)
			specialtyBases.PUT("/:id", baseController.UpdateSpecialtyBase)
			specialtyBases.DELETE("/:id", baseController.DeleteSpecialtyBase)
		}

		// 轮转计划模板管理
		rotationTemplates := protected.Group("/rotation-templates")
		{
			rotationTemplates.GET("", rotationController.GetRotationTemplates)
			rotationTemplates.POST("", rotationController.CreateRotationTemplate)
			rotationTemplates.PUT("/:id", rotationController.UpdateRotationTemplate)
			rotationTemplates.DELETE("/:id", rotationController.DeleteRotationTemplate)
		}

		// 轮转计划管理
		rotationPlans := protected.Group("/rotation-plans")
		{
			rotationPlans.GET("", rotationController.GetRotationPlans)
			rotationPlans.POST("", rotationController.CreateRotationPlan)
			rotationPlans.PUT("/:id", rotationController.UpdateRotationPlan)
			rotationPlans.DELETE("/:id", rotationController.DeleteRotationPlan)
			rotationPlans.POST("/batch", rotationController.BatchImportRotationPlans)
		}

		// 轮转表管理
		rotationSchedules := protected.Group("/rotation-schedules")
		{
			rotationSchedules.GET("", rotationController.GetRotationSchedules)
			rotationSchedules.POST("/generate", rotationController.GenerateRotationSchedules)
			rotationSchedules.GET("/export", rotationController.ExportRotationSchedules)
			rotationSchedules.POST("/import", rotationController.ImportRotationSchedules)
		}

		// 科室任务管理
		departmentTasks := protected.Group("/department-tasks")
		{
			departmentTasks.GET("", taskActivityController.GetDepartmentTasks)
			departmentTasks.POST("", taskActivityController.CreateDepartmentTask)
			departmentTasks.PUT("/:id", taskActivityController.UpdateDepartmentTask)
			departmentTasks.DELETE("/:id", taskActivityController.DeleteDepartmentTask)
		}

		// 教学活动管理
		teachingActivities := protected.Group("/teaching-activities")
		{
			teachingActivities.GET("", taskActivityController.GetTeachingActivities)
			teachingActivities.POST("", taskActivityController.CreateTeachingActivity)
			teachingActivities.PUT("/:id", taskActivityController.UpdateTeachingActivity)
			teachingActivities.DELETE("/:id", taskActivityController.DeleteTeachingActivity)
			teachingActivities.POST("/:id/sign-in", taskActivityController.SignInTeachingActivity)
			teachingActivities.POST("/:id/evaluate", taskActivityController.EvaluateTeachingActivity)
		}

		// 评价模板管理
		evaluationTemplates := protected.Group("/evaluation-templates")
		{
			evaluationTemplates.GET("", evaluationController.GetEvaluationTemplates)
			evaluationTemplates.POST("", evaluationController.CreateEvaluationTemplate)
			evaluationTemplates.PUT("/:id", evaluationController.UpdateEvaluationTemplate)
			evaluationTemplates.DELETE("/:id", evaluationController.DeleteEvaluationTemplate)
		}

		// 评价表管理
		evaluationForms := protected.Group("/evaluation-forms")
		{
			evaluationForms.GET("", evaluationController.GetEvaluationForms)
			evaluationForms.POST("", evaluationController.CreateEvaluationForm)
			evaluationForms.PUT("/:id", evaluationController.UpdateEvaluationForm)
			evaluationForms.DELETE("/:id", evaluationController.DeleteEvaluationForm)
			evaluationForms.POST("/:id/submit", evaluationController.SubmitEvaluationForm)
		}

		// 规培档案管理
		residentFiles := protected.Group("/resident-files")
		{
			residentFiles.GET("", residentFileController.GetResidentFiles)
			residentFiles.GET("/:id", residentFileController.GetResidentFile)
			residentFiles.POST("", residentFileController.CreateResidentFile)
			residentFiles.PUT("/:id", residentFileController.UpdateResidentFile)
			residentFiles.DELETE("/:id", residentFileController.DeleteResidentFile)
			residentFiles.GET("/:id/export", residentFileController.ExportResidentFile)
		}

		// 数据统计分析
		statistics := protected.Group("/statistics")
		{
			// statistics.GET("/outcome-summary", statisticsController.GetOutcomeSummary)
			// statistics.GET("/rotation-distribution", statisticsController.GetRotationDistribution)
			// statistics.GET("/teacher-workload", statisticsController.GetTeacherWorkload)
			// statistics.GET("/leave-statistics", statisticsController.GetLeaveStatistics)
			statistics.GET("/evaluation-statistics", statisticsController.GetEvaluationStatistics)
			// statistics.GET("/teaching-activity-statistics", statisticsController.GetTeachingActivityStatistics)
		}
	}

	// 使用模板控制器渲染页面
	renderTemplate := func(c *gin.Context, templateName, title string) {
		templateController.RenderTemplate(c, templateName, title, nil)
	}

	// 公共访问路由（无需认证的页面）
	publicPages := r.Group("")
	{
		// 管理端登录页
		publicPages.GET("/admin/login", func(c *gin.Context) {
			renderTemplate(c, "admin/login.html", "登录 - 住院医师规范化培训管理平台")
		})
		// 管理端注册页
		publicPages.GET("/admin/register", func(c *gin.Context) {
			renderTemplate(c, "admin/register.html", "注册 - 住院医师规范化培训管理平台")
		})
		// 移动端登录页
		publicPages.GET("/mobile/login", func(c *gin.Context) {
			renderTemplate(c, "mobile/login.html", "登录 - 住院医师规范化培训管理平台")
		})
		// 移动端注册页
		publicPages.GET("/mobile/register", func(c *gin.Context) {
			renderTemplate(c, "mobile/register.html", "注册 - 住院医师规范化培训管理平台")
		})
		// 登出路由
		publicPages.GET("/admin/logout", templateController.Logout)
		publicPages.GET("/mobile/logout", templateController.Logout)
	}

	// 管理平台路由（需要认证）
	admin := r.Group("/admin")
	admin.Use(middleware.Auth())
	{
		// 管理端首页
		admin.GET("", func(c *gin.Context) {
			renderTemplate(c, "admin/dashboard.html", "仪表盘 - 住院医师规范化培训管理平台")
		})
		// 管理端仪表盘
		admin.GET("/dashboard", func(c *gin.Context) {
			renderTemplate(c, "admin/dashboard.html", "仪表盘 - 住院医师规范化培训管理平台")
		})
		// 科室管理
		admin.GET("/departments", func(c *gin.Context) {
			renderTemplate(c, "admin/departments.html", "科室管理 - 住院医师规范化培训管理平台")
		})
		// 轮转计划管理
		admin.GET("/rotation-plans", func(c *gin.Context) {
			renderTemplate(c, "admin/rotation-plans.html", "轮转计划管理 - 住院医师规范化培训管理平台")
		})
		// 学员管理
		admin.GET("/users/students", func(c *gin.Context) {
			renderTemplate(c, "admin/users/students.html", "学员管理 - 住院医师规范化培训管理平台")
		})
		// 其他管理端页面路由
		admin.GET("/index", func(c *gin.Context) {
			renderTemplate(c, "admin/index.html", "住院医师规范化培训管理平台")
		})
	}

	// 手机端路由（需要认证）
	mobile := r.Group("/mobile")
	mobile.Use(middleware.Auth())
	{
		// 移动端首页
		mobile.GET("", func(c *gin.Context) {
			renderTemplate(c, "mobile/dashboard.html", "首页 - 住院医师规范化培训管理平台")
		})
		// 仪表盘
		mobile.GET("/dashboard", func(c *gin.Context) {
			renderTemplate(c, "mobile/dashboard.html", "首页 - 住院医师规范化培训管理平台")
		})
		// 轮转计划
		mobile.GET("/rotations", func(c *gin.Context) {
			renderTemplate(c, "mobile/rotations.html", "轮转计划 - 住院医师规范化培训管理平台")
		})
		// 教学活动
		mobile.GET("/activities", func(c *gin.Context) {
			renderTemplate(c, "mobile/activities.html", "教学活动 - 住院医师规范化培训管理平台")
		})
		// 个人中心
		mobile.GET("/profile", func(c *gin.Context) {
			renderTemplate(c, "mobile/profile.html", "个人中心 - 住院医师规范化培训管理平台")
		})
		// 其他移动端页面路由
		mobile.GET("/index", func(c *gin.Context) {
			renderTemplate(c, "mobile/index.html", "住院医师规范化培训管理平台")
		})
	}

	// 根路径重定向
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/admin")
	})
}
