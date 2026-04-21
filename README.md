# TickTrek - 任务追踪应用

TickTrek是一个简洁高效的任务追踪应用，帮助用户管理日常任务、习惯养成和学习进度。无论是打卡任务还是进度任务，TickTrek都能提供直观的可视化和便捷的管理功能。

## 功能特点

### 任务管理
- **创建任务**：支持创建两种类型的任务
  - 打卡任务：适用于需要重复完成的活动（如每日锻炼、阅读等）
  - 进度任务：适用于有明确目标的活动（如读书页数、学习进度等）
- **编辑任务**：随时修改任务标题、类型和目标数量
- **删除任务**：移除不再需要的任务
- **任务重置**：一键重置任务进度

### 进度追踪
- **打卡计数**：记录完成次数，直观展示完成比例
- **进度条显示**：可视化展示任务完成百分比
- **时间记录**：自动记录任务创建和最后更新时间

## 技术栈

### 前端
- **框架**：Vue 3 (使用Composition API)
- **构建工具**：Vite
- **样式**：纯CSS，采用Flex布局和响应式设计

### 后端
- **语言**：Go
- **Web框架**：Gin
- **数据库**：SQLite
- **API**：RESTful API设计

## 目录结构

```text
.
├── web/        # Vue 3 + Vite 前端
├── server/     # Go + Gin 后端
├── docker-compose.yaml
└── start-dev.sh
```

## 部署说明

### 前端部署
1. 安装依赖
   ```bash
   cd web
   npm install
   ```

2. 开发环境运行
   ```bash
   cd web
   npm run dev
   ```

3. 构建生产版本
   ```bash
   cd web
   npm run build
   ```

4. 预览生产构建
   ```bash
   cd web
   npm run preview
   ```

### 后端部署
1. 进入后端项目目录
   ```bash
   cd server
   ```

2. 运行后端服务
   ```bash
   go run main.go
   ```

3. 构建可执行文件
   ```bash
   go build -o ticktrek-server
   ```

4. 运行构建后的服务
   ```bash
   ./ticktrek-server
   ```

### docker compose 部署
1. 启动服务 :
   ```bash
   docker compose up -d --build
   ```
2. 访问应用 :
   - 前端: 打开浏览器访问 http://localhost
   - 后端 API: http://localhost:8080/api (也可以通过 http://localhost/api 访问)
3. 停止服务 :
   ```bash
   docker compose down
   ```
现在的架构既支持本地快速开发，也支持 Docker 容器化的一键部署。


## 使用说明

1. **创建任务**：点击界面上的"创建任务"按钮，填写任务信息并选择任务类型
2. **更新进度**：
   - 打卡任务：点击"+"按钮增加完成次数
   - 进度任务：使用页码控制器更新当前进度
3. **编辑任务**：点击任务卡片右下角的编辑按钮，修改任务信息
4. **删除任务**：点击任务卡片右下角的删除按钮，移除任务
5. **重置任务**：点击任务卡片右下角的重置按钮，将进度重置为0

## 开发环境要求

- Node.js 16+
- Go 1.16+
- npm 或 yarn

## 许可证

[MIT](LICENSE)
