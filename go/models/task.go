package models

import (
	"time"

	"gorm.io/gorm"
)

// Task 表示一个任务
type Task struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Title     string         `json:"title" gorm:"not null"`
	Type      string         `json:"type" gorm:"not null"` // checkin 或 progress
	Target    int            `json:"target" gorm:"not null"`
	Progress  int            `json:"progress" gorm:"default:0"` // 当前进度
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TaskRequest 表示创建或更新任务的请求
type TaskRequest struct {
	Title  string `json:"title" binding:"required"`
	Type   string `json:"type" binding:"required,oneof=checkin progress"`
	Target int    `json:"target" binding:"required,min=1"`
}

// TaskProgressRequest 表示更新任务进度的请求
type TaskProgressRequest struct {
	Progress int `json:"progress" binding:"required,min=0"`
}