package models

import (
	"time"

	"gorm.io/gorm"
)

// Evaluation 基础评价模型
type Evaluation struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	TemplateID     uint           `json:"template_id"`
	EvaluatorID    uint           `json:"evaluator_id"` // 评价人ID
	EvaluateeID    uint           `json:"evaluatee_id"` // 被评价人ID
	ResidentID     uint           `json:"resident_id"`  // 规培生ID
	DepartmentID   uint           `json:"department_id"`
	RotationID     uint           `json:"rotation_id"`                             // 轮转ID
	EvaluationType string         `gorm:"size:50;not null" json:"evaluation_type"` // 评价类型
	EvaluationDate time.Time      `json:"evaluation_date"`
	Score          float64        `json:"score"` // 评分
	OverallScore   float64        `json:"overall_score"`
	DetailedScores string         `gorm:"type:text" json:"detailed_scores"` // 详细评分JSON字符串
	Comments       string         `gorm:"size:1000" json:"comments"`
	Status         string         `gorm:"size:20;default:'completed'" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Template   EvaluationTemplate `gorm:"foreignKey:TemplateID" json:"template"`
	Evaluator  User               `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
	Evaluatee  User               `gorm:"foreignKey:EvaluateeID" json:"evaluatee"`
	Resident   User               `gorm:"foreignKey:ResidentID" json:"resident"`
	Department Department         `gorm:"foreignKey:DepartmentID" json:"department"`
}

// EvaluationTemplate 评价模板模型
type EvaluationTemplate struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Name           string         `gorm:"uniqueIndex;size:100;not null" json:"name"`
	Type           string         `gorm:"size:50;not null" json:"type"`   // 评价类型：mini_cex, soap, dops, 360
	EvaluationType string         `gorm:"size:50" json:"evaluation_type"` // 评价类型分类
	Description    string         `gorm:"size:200" json:"description"`
	Questions      string         `gorm:"type:text" json:"questions"` // 评价问题JSON字符串
	Status         string         `gorm:"size:20;default:'active'" json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Dimensions []EvaluationDimension `gorm:"foreignKey:TemplateID" json:"dimensions"`
}

// EvaluationDimension 评价维度模型
type EvaluationDimension struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	TemplateID  uint           `json:"template_id"`
	Name        string         `gorm:"size:100;not null" json:"name"`
	Description string         `gorm:"size:200" json:"description"`
	Weight      float64        `json:"weight"` // 权重
	Order       int            `json:"order"`  // 显示顺序
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Template EvaluationTemplate `gorm:"foreignKey:TemplateID" json:"template"`
}

// EvaluationForm 评价表模型
type EvaluationForm struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	TemplateID       uint           `json:"template_id"`
	EvaluatorID      uint           `json:"evaluator_id"` // 评价人
	EvaluateeID      uint           `json:"evaluatee_id"` // 被评价人
	ResidentID       uint           `json:"resident_id"`  // 规培生ID
	DepartmentID     uint           `json:"department_id"`
	RotationRecordID uint           `json:"rotation_record_id"`
	RotationID       uint           `json:"rotation_id"` // 轮转ID
	TotalScore       float64        `json:"total_score"`
	OverallScore     float64        `json:"overall_score"`
	Comments         string         `gorm:"size:500" json:"comments"`
	Responses        string         `gorm:"type:text" json:"responses"` // 回答内容JSON字符串
	Status           string         `gorm:"size:20;default:'completed'" json:"status"`
	EvaluationType   string         `gorm:"size:50" json:"evaluation_type"` // 评价类型
	SubmittedAt      time.Time      `json:"submitted_at"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Template       EvaluationTemplate    `gorm:"foreignKey:TemplateID" json:"template"`
	Evaluator      User                  `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
	Evaluatee      User                  `gorm:"foreignKey:EvaluateeID" json:"evaluatee"`
	Resident       User                  `gorm:"foreignKey:ResidentID" json:"resident"`
	Department     Department            `gorm:"foreignKey:DepartmentID" json:"department"`
	RotationRecord RotationRecord        `gorm:"foreignKey:RotationRecordID" json:"rotation_record"`
	ItemScores     []EvaluationItemScore `gorm:"foreignKey:FormID" json:"item_scores"`
}

// EvaluationItemScore 评价项得分模型
type EvaluationItemScore struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	FormID      uint           `json:"form_id"`
	DimensionID uint           `json:"dimension_id"`
	Score       float64        `json:"score"`
	Comments    string         `gorm:"size:200" json:"comments"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Form      EvaluationForm      `gorm:"foreignKey:FormID" json:"form"`
	Dimension EvaluationDimension `gorm:"foreignKey:DimensionID" json:"dimension"`
}

// FormativeEvaluation 形成性评价模型
type FormativeEvaluation struct {
	ID                  uint           `gorm:"primaryKey" json:"id"`
	ResidentID          uint           `json:"resident_id"`                           // 规培生ID
	TeacherID           uint           `json:"teacher_id"`                            // 带教老师ID
	DepartmentID        uint           `json:"department_id"`                         // 科室ID
	RotationRecordID    uint           `json:"rotation_record_id"`                    // 轮转记录ID
	EvaluationDate      time.Time      `json:"evaluation_date"`                       // 评价日期
	ProfessionalSkills  float64        `json:"professional_skills"`                   // 专业技能评分
	ClinicalThinking    float64        `json:"clinical_thinking"`                     // 临床思维评分
	CommunicationSkills float64        `json:"communication_skills"`                  // 沟通能力评分
	LearningAttitude    float64        `json:"learning_attitude"`                     // 学习态度评分
	TotalScore          float64        `json:"total_score"`                           // 总分
	Strengths           string         `gorm:"size:500" json:"strengths"`             // 优点
	AreasForImprovement string         `gorm:"size:500" json:"areas_for_improvement"` // 改进方向
	Suggestions         string         `gorm:"size:500" json:"suggestions"`           // 建议
	Status              string         `gorm:"size:20;default:'completed'" json:"status"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	DeletedAt           gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Resident       User           `gorm:"foreignKey:ResidentID" json:"resident"`
	Teacher        User           `gorm:"foreignKey:TeacherID" json:"teacher"`
	Department     Department     `gorm:"foreignKey:DepartmentID" json:"department"`
	RotationRecord RotationRecord `gorm:"foreignKey:RotationRecordID" json:"rotation_record"`
}

// RotationEvaluation 轮转评价模型
type RotationEvaluation struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	RotationRecordID     uint           `json:"rotation_record_id"`               // 轮转记录ID
	ResidentID           uint           `json:"resident_id"`                      // 规培生ID
	DepartmentID         uint           `json:"department_id"`                    // 科室ID
	EvaluatorID          uint           `json:"evaluator_id"`                     // 评价人ID
	EvaluationDate       time.Time      `json:"evaluation_date"`                  // 评价日期
	OverallScore         float64        `json:"overall_score"`                    // 总体评分
	ClinicalSkills       float64        `json:"clinical_skills"`                  // 临床技能评分
	KnowledgeMastery     float64        `json:"knowledge_mastery"`                // 知识掌握评分
	Professionalism      float64        `json:"professionalism"`                  // 职业素养评分
	Teamwork             float64        `json:"teamwork"`                         // 团队合作评分
	SelfDirectedLearning float64        `json:"self_directed_learning"`           // 自主学习能力评分
	Comments             string         `gorm:"size:1000" json:"comments"`        // 评价意见
	Recommendations      string         `gorm:"size:1000" json:"recommendations"` // 改进建议
	Passed               bool           `json:"passed"`                           // 是否通过轮转
	Status               string         `gorm:"size:20;default:'completed'" json:"status"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	RotationRecord RotationRecord `gorm:"foreignKey:RotationRecordID" json:"rotation_record"`
	Resident       User           `gorm:"foreignKey:ResidentID" json:"resident"`
	Department     Department     `gorm:"foreignKey:DepartmentID" json:"department"`
	Evaluator      User           `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
}

// MonthlyEvaluation 月度评价模型
type MonthlyEvaluation struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	ResidentID           uint           `json:"resident_id"`                        // 规培生ID
	DepartmentID         uint           `json:"department_id"`                      // 科室ID
	EvaluatorID          uint           `json:"evaluator_id"`                       // 评价人ID
	EvaluationYear       int            `json:"evaluation_year"`                    // 评价年份
	EvaluationMonth      int            `json:"evaluation_month"`                   // 评价月份
	OverallScore         float64        `json:"overall_score"`                      // 月度总体评分
	ProfessionalGrowth   float64        `json:"professional_growth"`                // 专业成长评分
	ClinicalPerformance  float64        `json:"clinical_performance"`               // 临床表现评分
	KnowledgeApplication float64        `json:"knowledge_application"`              // 知识应用评分
	AttendanceScore      float64        `json:"attendance_score"`                   // 出勤表现评分
	MonthlySummary       string         `gorm:"size:1000" json:"monthly_summary"`   // 月度总结
	DevelopmentPlans     string         `gorm:"size:1000" json:"development_plans"` // 下月发展计划
	Status               string         `gorm:"size:20;default:'completed'" json:"status"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Resident   User       `gorm:"foreignKey:ResidentID" json:"resident"`
	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`
	Evaluator  User       `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
}

// AnnualEvaluation 年度评价模型
type AnnualEvaluation struct {
	ID                    uint           `gorm:"primaryKey" json:"id"`
	ResidentID            uint           `json:"resident_id"`                        // 规培生ID
	DepartmentID          uint           `json:"department_id"`                      // 科室ID
	EvaluatorID           uint           `json:"evaluator_id"`                       // 评价人ID
	EvaluationYear        int            `json:"evaluation_year"`                    // 评价年份
	OverallAnnualScore    float64        `json:"overall_annual_score"`               // 年度总体评分
	ClinicalCompetence    float64        `json:"clinical_competence"`                // 临床能力评分
	ProfessionalKnowledge float64        `json:"professional_knowledge"`             // 专业知识评分
	Professionalism       float64        `json:"professionalism"`                    // 职业素养评分
	ResearchContribution  float64        `json:"research_contribution"`              // 科研贡献评分
	TeachingParticipation float64        `json:"teaching_participation"`             // 教学参与评分
	AnnualSummary         string         `gorm:"size:2000" json:"annual_summary"`    // 年度总结
	YearEndComments       string         `gorm:"size:2000" json:"year_end_comments"` // 年终评语
	TrainingProgress      string         `gorm:"size:1000" json:"training_progress"` // 培训进展
	NextYearGoals         string         `gorm:"size:1000" json:"next_year_goals"`   // 下一年目标
	PassedYear            bool           `json:"passed_year"`                        // 是否通过年度考核
	Status                string         `gorm:"size:20;default:'completed'" json:"status"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Resident   User       `gorm:"foreignKey:ResidentID" json:"resident"`
	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`
	Evaluator  User       `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
}

// GraduationEvaluation 毕业评价模型
type GraduationEvaluation struct {
	ID                     uint           `gorm:"primaryKey" json:"id"`
	ResidentID             uint           `json:"resident_id"`                          // 规培生ID
	DepartmentID           uint           `json:"department_id"`                        // 科室ID
	EvaluatorID            uint           `json:"evaluator_id"`                         // 评价人ID
	EvaluationYear         int            `json:"evaluation_year"`                      // 评价年份
	GraduationDate         time.Time      `json:"graduation_date"`                      // 毕业日期
	OverallGraduationScore float64        `json:"overall_graduation_score"`             // 毕业总评分
	ClinicalCompetence     float64        `json:"clinical_competence"`                  // 临床能力评分
	ProfessionalKnowledge  float64        `json:"professional_knowledge"`               // 专业知识评分
	Professionalism        float64        `json:"professionalism"`                      // 职业素养评分
	ResearchAchievement    float64        `json:"research_achievement"`                 // 科研成果评分
	MedicalRecordsQuality  float64        `json:"medical_records_quality"`              // 病历质量评分
	CaseAnalysis           float64        `json:"case_analysis"`                        // 病例分析能力评分
	GraduationSummary      string         `gorm:"size:2000" json:"graduation_summary"`  // 毕业总结
	GraduationComments     string         `gorm:"size:2000" json:"graduation_comments"` // 毕业评语
	TrainingCompletion     string         `gorm:"size:1000" json:"training_completion"` // 培训完成情况
	FutureDevelopment      string         `gorm:"size:1000" json:"future_development"`  // 未来发展建议
	PassedGraduation       bool           `json:"passed_graduation"`                    // 是否通过毕业考核
	Status                 string         `gorm:"size:20;default:'completed'" json:"status"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	DeletedAt              gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	Resident   User       `gorm:"foreignKey:ResidentID" json:"resident"`
	Department Department `gorm:"foreignKey:DepartmentID" json:"department"`
	Evaluator  User       `gorm:"foreignKey:EvaluatorID" json:"evaluator"`
}
