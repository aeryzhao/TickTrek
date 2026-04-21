# TickTrek 产品需求文档 (PRD)

## 1. 项目概述
TickTrek 是一个简洁的任务管理应用，旨在帮助用户追踪和管理日常任务。它支持不同类型的任务（如打卡型和进度型），并提供直观的进度可视化。

## 2. 功能需求

### 2.1 任务管理
用户可以对任务进行全生命周期的管理：
- **创建任务**：
  - 输入任务名称。
  - 选择任务类型（打卡任务 / 进度任务）。
  - 设置目标值（如打卡次数或总页数）。
- **查看任务**：
  - 在主页查看所有任务列表。
  - 任务按类型分类显示或统一显示。
- **编辑任务**：
  - 修改任务名称。
  - 修改任务目标值。
  - 修改任务类型。
- **删除任务**：
  - 将不再需要的任务从列表中移除。

### 2.2 任务类型与进度追踪
系统支持两种核心任务类型：

#### A. 打卡任务 (Check-in Task)
- **适用场景**：习惯养成、每日重复性事务（如“喝8杯水”）。
- **交互方式**：
  - 点击打卡按钮增加当前计数。
  - 进度以 `当前次数 / 目标次数` 显示。
  - 达到目标次数后标记为完成。

#### B. 进度任务 (Progress Task)
- **适用场景**：长期项目、阅读、学习进度（如“阅读100页书”）。
- **交互方式**：
  - 输入具体的当前进度值（如当前读到第 50 页）。
  - 进度以百分比或 `当前值 / 总目标` 显示。
  - 进度条可视化展示完成度。

## 3. 技术架构

### 3.1 前端 (Frontend)
- **框架**：Vue 3
- **构建工具**：Vite
- **代码目录**：`web/`
- **主要组件**：
  - `TaskCreator.vue`: 任务创建弹窗。
  - `TaskEditor.vue`: 任务编辑弹窗。
  - `CheckInTask.vue`: 打卡任务展示组件。
  - `ProgressTask.vue`: 进度任务展示组件。
- **通信**：使用 Fetch API 与后端交互。

### 3.2 后端 (Backend)
- **语言**：Go (Golang)
- **Web 框架**：Gin
- **ORM 框架**：GORM
- **代码目录**：`server/`
- **数据库**：SQLite (数据文件存储在 `data/ticktrek.db`)

### 3.3 部署 (Deployment)
- **容器化**：Docker & Docker Compose
- **目录组织**：
  - `web/`: 前端源码、前端 Dockerfile、Nginx 配置
  - `server/`: 后端源码、后端 Dockerfile、SQLite 数据目录
- **服务编排**：
  - `frontend`: Nginx 托管静态资源，反向代理 API 请求。
  - `backend`: Go 二进制文件运行服务。
- **网络**：内部网络 `ticktrek-network` 互联。

## 4. 数据模型

### Task (任务)
| 字段名 | 类型 | 描述 |
| :--- | :--- | :--- |
| `id` | uint | 主键 ID |
| `title` | string | 任务标题 |
| `type` | string | 任务类型 (`checkin` 或 `progress`) |
| `target` | int | 目标值 (打卡总数或总进度) |
| `progress` | int | 当前进度值 (默认 0) |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 更新时间 |
| `deleted_at` | datetime | 软删除时间 |

## 5. API 接口定义

| 方法 | 路径 | 描述 |
| :--- | :--- | :--- |
| GET | `/api/tasks/` | 获取所有任务列表 |
| GET | `/api/tasks/:id` | 获取指定任务详情 |
| POST | `/api/tasks/` | 创建新任务 |
| PUT | `/api/tasks/:id` | 更新任务信息 (标题、类型、目标) |
| PATCH | `/api/tasks/:id/progress` | 更新任务进度 |
| DELETE | `/api/tasks/:id` | 删除任务 |

## 6. 非功能需求
- **数据持久化**：Docker 容器重启后数据不丢失（通过 Volume 挂载 `server/data`）。
- **响应式设计**：界面应适配不同屏幕尺寸。
- **跨域处理**：开发环境使用 Vite Proxy，生产环境使用 Nginx 反向代理解决跨域问题。
