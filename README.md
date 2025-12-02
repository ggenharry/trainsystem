# 住院医师规范化培训管理平台

## 系统简介

住院医师规范化培训管理平台是一个基于Web的信息系统，用于管理住院医师规范化培训的全过程，包括人员管理、科室管理、轮转排班、基地和科室管理、科室任务和教学活动、形成性评价工具、规培档案管理、数据统计分析等功能。

## 技术栈

### 后端
- **开发语言**：Golang 1.20+
- **Web框架**：Gin 1.9.0+
- **数据库**：PostgreSQL 14.0+
- **缓存**：Redis 7.0+
- **ORM库**：GORM 1.25.0+
- **认证授权**：JWT
- **对象存储**：MinIO
- **消息队列**：RabbitMQ
- **日志库**：Zap
- **监控系统**：Prometheus + Grafana

### 前端
- **HTML5** + **CSS3** + **JavaScript**
- **Bootstrap 5**：响应式设计
- **Font Awesome**：图标库

## 系统功能

### 1. 人员管理
- 支持手动添加或批量导入学员、导师、老师、科室管理员、基地管理员
- 可对人员进行角色分配，管理各用户的角色和功能权限
- 支持批量更新上传人员信息
- 支持对特定账号进行锁定和解锁

### 2. 科室管理
- 系统将各专业所需轮转的国家规范科室录入
- 可根据医院实际科室情况，进行自定义匹配关系的设置

### 3. 轮转排班
- 按要求制定轮转计划模板，支持以月为单位设置轮转所需时间
- 可以根据设置好的轮转计划自动生成轮转表，支持轮转表导出
- 轮转计划包括必轮科室、选轮科室以及合并轮转
- 支持手动轮转计划单个录入，或批量导入
- 支持学员自主选择选轮科室及合并轮转科室
- 支持按科室-学员轴或学员-科室轴显示轮转表
- 支持以科室时间表的形式排列学员轮转情况
- 支持对学员进行补轮转安排
- 可以查看各科室轮转学员分布情况
- 支持对学员进行分组管理

### 4. 基地和科室管理
- 可以指定专业责任导师，管理学员入科报到
- 分配轮转科室的带教老师
- 支持对导师关系解除进行审核
- 实现学员报到、入科宣教资料管理、考勤管理等
- 支持学员填写轮转过程培训资料
- 可以提出各项申请，包括请假申请、出科申请、年度申请、结业申请等
- 出科管理、可以查询学员出科评价
- 展示学员在科室教学及临床活动项目一览表

### 5. 科室任务和教学活动
- 按要求在系统中制定科室任务
- 需要学员完成的科室任务可以在系统中上传，由带教老师或科室管理员进行质量审核
- 可以设置教学活动，教师安排活动可以生成活动月历表
- 支持教学活动发布，可以添加课程附件和课程资源
- 进行教学活动签到管理，支持二维码签到
- 支持对教学活动进行评价和总结
- 支持线上资料学习
- 支持手机移动端
- "理论考试"作为公共模块部署在平台中

### 6. 形成性评价工具
- 系统内置信息化Mini-CEX评价流程，以及信息化Mini-CEX量表
- 系统内置信息化SOAP病例评价流程，以及信息化SOAP病例量表
- 系统内置信息化DOPS量表评价流程，以及信息化DOPS量表
- 360度反馈评价量表
- 评价表编辑器：系统内置默认评价表，同时内置评价表编辑器功能
- "评价模板设置"作为公共模块

### 7. 规培档案管理
- 学员完成住院医师规范化培训后，系统能够生成学员专属的规培档案
- 规培档案内记录了学员在住院医师规范化培训过程中参与过的每个轮转科室
- 规培档案内记录的所有科室任务活动以轮转科室为单位、各任务分类的不同，按照完成时间排序整理
- 可以记录学员完成每次活动的形成性评价记录
- 支持规培档案的统计、查看与导出
- 可设置学员上传档案的时间范围
- 系统支持通过导出规培档案，将规培过程中的数据生成文档

### 8. 数据统计分析
- 出科汇总：系统可以展示学员在科室教学及临床活动项目一览表
- 可以按月度或年度查看各科室轮转学员人数
- 教师工作量统计：支持查看教师具体月份或者年度工作量
- 请假统计：可以按月份查看每个学员的出勤、迟到早退和请假的天数
- 评价情况统计：可以根据带教老师或者科室查询评价的学员人数、评价得分等数量统计
- 学员参加教学活动统计：可以根据时间段查询学员参加的教学活动数量和具体教学活动信息
- 科室教学活动统计：可以根据时间段查询各科室各类教学活动的数量和具体教学活动信息
- 出科考核统计：可以查看学员出科考核次数和出科考核详情

## 系统架构

系统采用分层架构设计，包括：

1. **路由层**：负责处理HTTP请求，路由分发，参数绑定，响应处理等
2. **控制器层**：负责处理业务逻辑的入口，参数验证，调用服务层，返回响应等
3. **服务层**：负责处理具体的业务逻辑，调用数据访问层，处理事务等
4. **数据访问层**：负责与数据库交互，执行CRUD操作，处理数据库事务等
5. **模型层**：负责定义数据模型，包括数据库表结构，关联关系等
6. **中间件层**：负责处理认证授权，日志记录，错误处理，性能监控等横切关注点

## 安装和运行

### 1. 环境准备

- 安装Golang 1.20+：https://golang.org/dl/
- 安装PostgreSQL 14.0+：https://www.postgresql.org/download/
- 安装Redis 7.0+：https://redis.io/download/
- 安装MinIO：https://min.io/download
- 安装RabbitMQ：https://www.rabbitmq.com/download.html

### 2. 克隆代码

```bash
git clone https://github.com/your-repo/residency-training-management.git
cd residency-training-management
```

### 3. 配置环境变量

创建`.env`文件，配置以下环境变量：

```
ENVIRONMENT=development
DATABASE_URL=host=localhost user=postgres password=postgres dbname=residency_training port=5432 sslmode=disable TimeZone=Asia/Shanghai
JWT_SECRET=your-secret-key
SERVER_PORT=8080
REDIS_URL=localhost:6379
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_USE_SSL=false
```

### 4. 安装依赖

```bash
go mod tidy
```

### 5. 运行系统

```bash
go run backend/main.go
```

系统将在`http://localhost:8080`启动。

### 6. 访问系统

- **管理平台**：http://localhost:8080/admin
- **手机端**：http://localhost:8080/mobile
- **API文档**：http://localhost:8080/swagger/index.html

## 目录结构

```
.
├── backend/           # 后端代码
│   ├── api/           # API路由
│   ├── config/        # 配置管理
│   ├── controllers/   # 控制器
│   ├── middleware/    # 中间件
│   ├── models/        # 数据模型
│   ├── repository/    # 数据访问层
│   ├── services/      # 业务逻辑层
│   ├── utils/         # 工具类
│   └── main.go        # 主入口文件
├── frontend/          # 前端代码
│   ├── admin/         # 管理平台前端
│   └── mobile/        # 手机端前端
├── templates/         # HTML模板
│   ├── admin/         # 管理平台模板
│   └── mobile/        # 手机端模板
├── static/            # 静态文件
│   ├── css/           # CSS文件
│   ├── js/            # JavaScript文件
│   └── images/        # 图片文件
├── .env               # 环境变量配置
├── go.mod             # Go模块依赖
├── go.sum             # Go模块依赖校验
└── README.md          # 项目说明文档
```

## API文档

系统使用Swagger生成API文档，访问地址：http://localhost:8080/swagger/index.html

## 开发说明

### 1. 代码规范

- 遵循Go语言官方代码规范：https://golang.org/doc/effective_go.html
- 使用`go fmt`格式化代码
- 使用`golint`检查代码质量

### 2. 数据库迁移

系统使用GORM的自动迁移功能，在启动时自动创建或更新数据库表结构。

### 3. 测试

```bash
go test ./...
```

### 4. 构建

```bash
go build -o residency-training backend/main.go
```

## 部署说明

### 1. Docker部署

创建`Dockerfile`和`docker-compose.yml`文件，使用Docker Compose部署系统。

### 2. Kubernetes部署

创建Kubernetes资源清单文件，使用Kubernetes部署系统。

## 联系方式

如有问题或建议，请联系：

- 邮箱：your-email@example.com
- 电话：12345678900

## 许可证

本项目采用MIT许可证，详见LICENSE文件。
