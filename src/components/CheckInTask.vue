<script setup>
import { ref, watch, onMounted, computed } from 'vue'

const props = defineProps({
  id: {
    type: Number,
    required: true
  },
  title: {
    type: String,
    required: true
  },
  target: {
    type: Number,
    default: 1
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

// 当前打卡次数
const count = ref(props.initialProgress || 0)

// 是否已完成目标
const isCompleted = ref(count.value >= props.target)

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

// 监听count变化，更新完成状态
watch(count, (newCount) => {
  isCompleted.value = newCount >= props.target
})

// 更新任务进度到服务器
async function updateProgress(newProgress) {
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
    count.value = newProgress
  } catch (error) {
    errorMessage.value = error.message
    console.error('更新任务进度出错:', error)
  } finally {
    isLoading.value = false
  }
}

// 增加打卡次数
async function increment() {
  if (count.value < props.target && !isLoading.value) {
    await updateProgress(count.value + 1)
  }
}

// 减少打卡次数
async function decrement() {
  if (count.value > 0 && !isLoading.value) {
    await updateProgress(count.value - 1)
  }
}

// 重置打卡次数
async function reset() {
  if (!isLoading.value) {
    await updateProgress(0)
  }
}
</script>

<template>
  <div class="task-card">
    <div class="task-header">
      <h3>{{ title }}</h3>
      <span class="status" :class="{ completed: isCompleted }">
        {{ isCompleted ? '已完成' : '进行中' }}
      </span>
    </div>
    
    <div class="task-body">
      <div class="counter">
        <button 
          @click="decrement" 
          :disabled="count <= 0 || isLoading" 
          class="counter-btn"
        >
          -
        </button>
        <div class="count-display">
          <span class="count">{{ count }}</span>
          <span class="separator">/</span>
          <span class="target">{{ target }}</span>
        </div>
        <button 
          @click="increment" 
          :disabled="count >= target || isLoading" 
          class="counter-btn"
        >
          +
        </button>
      </div>
      
      <div class="progress-indicator">
        <div class="progress-bar">
          <div 
            class="progress-fill" 
            :style="{ width: `${Math.min(count / target * 100, 100)}%` }"
          ></div>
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
          @click="reset" 
          :disabled="count === 0 || isLoading" 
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
.task-card {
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
  margin-bottom: 1rem;
}

.task-header h3 {
  margin: 0;
  font-size: 1.2rem;
}

.status {
  font-size: 0.8rem;
  padding: 0.25rem 0.5rem;
  border-radius: 12px;
  background-color: #e9e9e9;
}

.status.completed {
  background-color: #4caf50;
  color: white;
}

.task-body {
  margin-bottom: 1rem;
}

.counter {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 1rem;
}

.counter-btn {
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

.counter-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.count-display {
  display: flex;
  align-items: center;
  font-size: 1.5rem;
}

.count {
  font-weight: bold;
  color: #646cff;
}

.separator {
  margin: 0 0.5rem;
  color: #666;
}

.target {
  color: #888;
}

.progress-indicator {
  margin-top: 0.5rem;
}

.progress-bar {
  height: 8px;
  background-color: #e9e9e9;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background-color: #646cff;
  border-radius: 4px;
  transition: width 0.3s ease;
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