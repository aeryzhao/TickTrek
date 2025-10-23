package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"ticktrek/models"
)

// TaskController 处理任务相关的请求
type TaskController struct {
	DB *gorm.DB
}

// NewTaskController 创建一个新的任务控制器
func NewTaskController(db *gorm.DB) *TaskController {
	return &TaskController{DB: db}
}

// GetAllTasks 获取所有任务
func (tc *TaskController) GetAllTasks(c *gin.Context) {
	var tasks []models.Task

	// 获取任务类型参数
	taskType := c.Query("type")
	result := tc.DB

	// 如果指定了类型，则按类型筛选
	if taskType != "" {
		result = result.Where("type = ?", taskType)
	}

	// 查询任务列表
	result = result.Find(&tasks)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取任务列表失败"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// GetTask 获取单个任务
func (tc *TaskController) GetTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	var task models.Task
	result := tc.DB.First(&task, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// CreateTask 创建新任务
func (tc *TaskController) CreateTask(c *gin.Context) {
	var request models.TaskRequest

	// 绑定请求数据
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	// 创建任务
	task := models.Task{
		Title:  request.Title,
		Type:   request.Type,
		Target: request.Target,
	}

	// 保存到数据库
	result := tc.DB.Create(&task)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建任务失败"})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// UpdateTask 更新任务
func (tc *TaskController) UpdateTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	// 检查任务是否存在
	var task models.Task
	result := tc.DB.First(&task, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	// 绑定请求数据
	var request models.TaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	// 更新任务
	task.Title = request.Title
	task.Type = request.Type
	task.Target = request.Target

	// 保存到数据库
	result = tc.DB.Save(&task)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新任务失败"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTaskProgress 更新任务进度
func (tc *TaskController) UpdateTaskProgress(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	// 检查任务是否存在
	var task models.Task
	result := tc.DB.First(&task, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	// 绑定请求数据
	var request models.TaskProgressRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请求数据"})
		return
	}

	// 验证进度值不超过目标值
	if request.Progress > task.Target {
		c.JSON(http.StatusBadRequest, gin.H{"error": "进度不能超过目标值"})
		return
	}

	// 更新任务进度
	task.Progress = request.Progress

	// 保存到数据库
	result = tc.DB.Save(&task)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新任务进度失败"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask 删除任务
func (tc *TaskController) DeleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的任务ID"})
		return
	}

	// 检查任务是否存在
	var task models.Task
	result := tc.DB.First(&task, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "任务不存在"})
		return
	}

	// 删除任务
	result = tc.DB.Delete(&task)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除任务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "任务已删除"})
}
