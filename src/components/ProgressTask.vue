<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  id: {
    type: Number,
    required: true
  },
  title: {
    type: String,
    required: true
  },
  totalPages: {
    type: Number,
    required: true
  },
  initialProgress: {
    type: Number,
    default: 0
  },
  createdAt: {
    type: String,
    default: ''
  },
  updatedAt: {
    type: String,
    default: ''
  }
})

// API基础URL
const API_URL = 'http://localhost:8080/api'

// 当前阅读页数
const currentPage = ref(props.initialProgress || 0)

// 加载状态
const isLoading = ref(false)

// 错误信息
const errorMessage = ref('')

// 格式化创建时间
const formattedCreatedAt = computed(() => {
  if (!props.createdAt) return ''
  return formatDate(props.createdAt)
})

// 格式化更新时间
const formattedUpdatedAt = computed(() => {
  if (!props.updatedAt) return ''
  return formatDate(props.updatedAt)
})

// 格式化日期函数
function formatDate(dateString) {
  if (!dateString) return ''
  const date = new Date(dateString)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 计算完成百分比
const progressPercentage = computed(() => {
  return Math.min(Math.round((currentPage.value / props.totalPages) * 100), 100)
})

// 是否已完成
const isCompleted = computed(() => {
  return currentPage.value >= props.totalPages
})

// 更新任务进度到服务器
async function updateProgressToServer(newProgress) {
  try {
    isLoading.value = true
    errorMessage.value = ''
    
    console.log(`正在发送请求到: ${API_URL}/tasks/${props.id}/progress`)
    const response = await fetch(`${API_URL}/tasks/${props.id}/progress`, {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify({ progress: newProgress }),
      mode: 'cors',
      credentials: 'include'
    })
    
    if (!response.ok) {
      const errorText = await response.text()
      console.error('服务器响应错误:', response.status, errorText)
      throw new Error(`更新任务进度失败: ${response.status} ${errorText || ''}`)
    }
    
    // 更新成功
    currentPage.value = newProgress
  } catch (error) {
    errorMessage.value = error.message
    console.error('更新任务进度出错:', error)
  } finally {
    isLoading.value = false
  }
}

// 更新当前页数
async function updateCurrentPage(event) {
  const value = parseInt(event.target.value)
  if (!isNaN(value) && value >= 0 && !isLoading.value) {
    const newValue = Math.min(value, props.totalPages)
    if (newValue !== currentPage.value) {
      await updateProgressToServer(newValue)
    }
  }
}

// 增加页数
async function incrementPage() {
  if (currentPage.value < props.totalPages && !isLoading.value) {
    await updateProgressToServer(currentPage.value + 1)
  }
}

// 减少页数
async function decrementPage() {
  if (currentPage.value > 0 && !isLoading.value) {
    await updateProgressToServer(currentPage.value - 1)
  }
}

// 重置进度
async function resetProgress() {
  if (!isLoading.value) {
    await updateProgressToServer(0)
  }
}
</script>

<template>
  <div class="progress-task-card">
    <div class="task-header">
      <h3>{{ title }}</h3>
      <span class="status" :class="{ completed: isCompleted }">
        {{ isCompleted ? '已完成' : progressPercentage + '%' }}
      </span>
    </div>
    
    <div class="task-body">
      <div class="progress-bar-container">
        <div class="progress-bar">
          <div 
            class="progress-fill" 
            :style="{ width: `${progressPercentage}%` }"
            :class="{ completed: isCompleted }"
          ></div>
        </div>
      </div>
      
      <div class="page-counter">
        <div class="page-input-group">
          <button 
            @click="decrementPage" 
            :disabled="currentPage <= 0 || isLoading" 
            class="page-btn"
          >
            -
          </button>
          <input 
            type="number" 
            :value="currentPage" 
            @input="updateCurrentPage" 
            class="page-input"
            :max="totalPages"
            min="0"
            :disabled="isLoading"
          />
          <button 
            @click="incrementPage" 
            :disabled="currentPage >= totalPages || isLoading" 
            class="page-btn"
          >
            +
          </button>
        </div>
        <div class="page-total">
          <span>共 {{ totalPages }} 页</span>
        </div>
      </div>
      
      <div v-if="errorMessage" class="error-message">
        {{ errorMessage }}
      </div>
      
      <div v-if="isLoading" class="loading-indicator">
        更新中...
      </div>
    </div>
    
    <div class="task-footer">
      <div class="time-info">
        <span v-if="formattedCreatedAt" class="time-created">创建: {{ formattedCreatedAt }}</span>
        <span v-if="formattedUpdatedAt" class="time-updated">更新: {{ formattedUpdatedAt }}</span>
      </div>
      <div class="action-buttons">
        <button 
          @click="resetProgress" 
          :disabled="currentPage === 0 || isLoading" 
          class="reset-btn"
        >
          重置
        </button>
        <button 
          @click="$emit('edit-task', props.id)" 
          :disabled="isLoading" 
          class="edit-btn"
        >
          编辑
        </button>
        <button 
          @click="$emit('delete-task', props.id)" 
          :disabled="isLoading" 
          class="delete-btn"
        >
          删除
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.progress-task-card {
  background-color: #ffffff;
  border-radius: 12px;
  padding: 1.5rem;
  margin-bottom: 1rem;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 400px;
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.task-header h3 {
  margin: 0;
  font-size: 1.2rem;
}

.status {
  font-size: 0.9rem;
  padding: 0.25rem 0.5rem;
  border-radius: 12px;
  background-color: #e9e9e9;
  min-width: 48px;
  text-align: center;
}

.status.completed {
  background-color: #4caf50;
  color: white;
}

.task-body {
  margin-bottom: 1.5rem;
}

.progress-bar-container {
  margin-bottom: 1.5rem;
}

.progress-bar {
  height: 12px;
  background-color: #e9e9e9;
  border-radius: 6px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background-color: #646cff;
  border-radius: 6px;
  transition: width 0.3s ease;
}

.progress-fill.completed {
  background-color: #4caf50;
}

.page-counter {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.page-input-group {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.page-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.2rem;
  padding: 0;
  background-color: #e9e9e9;
}

.page-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.page-input {
  flex: 1;
  background-color: #e9e9e9;
  border: none;
  border-radius: 8px;
  padding: 0.5rem;
  color: #333;
  text-align: center;
  font-size: 1.1rem;
}

.page-input:focus {
  outline: 1px solid #646cff;
}

.page-total {
  text-align: right;
  font-size: 0.9rem;
  color: #888;
}

.task-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 1rem;
}

.time-info {
  display: flex;
  flex-direction: column;
  font-size: 0.7rem;
  color: #888;
  line-height: 1.2;
}

.time-created, .time-updated {
  white-space: nowrap;
}

.action-buttons {
  display: flex;
  gap: 0.5rem;
}

.reset-btn, .edit-btn, .delete-btn {
  background-color: transparent;
  border: 1px solid #666;
  color: #888;
  font-size: 0.8rem;
  padding: 0.4rem 0.8rem;
  border-radius: 4px;
}

.reset-btn:hover:not(:disabled) {
  border-color: #888;
  color: #aaa;
}

.edit-btn:hover:not(:disabled) {
  border-color: #2196f3;
  color: #2196f3;
}

.delete-btn:hover:not(:disabled) {
  border-color: #f44336;
  color: #f44336;
}

.reset-btn:disabled, .edit-btn:disabled, .delete-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.error-message {
  color: #e53935;
  font-size: 0.8rem;
  margin-top: 0.5rem;
  text-align: center;
  padding: 0.5rem;
  background-color: rgba(229, 57, 53, 0.1);
  border-radius: 4px;
}

.loading-indicator {
  color: #646cff;
  font-size: 0.8rem;
  margin-top: 0.5rem;
  text-align: center;
  font-style: italic;
}
</style>