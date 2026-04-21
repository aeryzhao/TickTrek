# TickTrek 后端 API

这是 TickTrek 任务追踪应用的后端 API，使用 Go 语言和 Gin 框架开发，使用 GORM 作为 ORM 框架，SQLite 作为数据库。

## 功能

- 创建任务（打卡任务和进度任务）
- 获取任务列表
- 获取单个任务详情
- 更新任务
- 删除任务

## 技术栈

- Go
- Gin (Web 框架)
- GORM (ORM 框架)
- SQLite (数据库)

## 项目结构

```
/server
├── main.go           # 主程序入口
├── controllers/      # 控制器
│   └── task_controller.go
├── models/           # 数据模型
│   └── task.go
└── go.mod            # Go 模块定义
```

## API 端点

| 方法   | 路径           | 描述         |
|--------|---------------|-------------|
| GET    | /api/tasks    | 获取所有任务   |
| GET    | /api/tasks/:id | 获取单个任务   |
| POST   | /api/tasks    | 创建新任务     |
| PUT    | /api/tasks/:id | 更新任务      |
| DELETE | /api/tasks/:id | 删除任务      |

## 安装和运行

### 前提条件

- Go 1.16 或更高版本
- 安装依赖项：
  ```
  go mod tidy
  ```

### 运行

```bash
# 进入 server 目录
cd server

# 运行应用
go run main.go
```

服务器将在 http://localhost:8080 上运行。

## 与前端集成

前端应用通过 API 调用与后端交互。主要集成点是：

1. 在 `TaskCreator.vue` 中，通过 `fetch` API 调用 `/api/tasks` 端点创建新任务
2. 在 `App.vue` 中，通过 `fetch` API 调用 `/api/tasks` 端点获取任务列表

## 示例请求

### 创建任务

```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title":"每日健身","type":"checkin","target":5}'
```

### 获取所有任务

```bash
curl http://localhost:8080/api/tasks
```

### 获取特定类型的任务

```bash
curl http://localhost:8080/api/tasks?type=checkin
```
