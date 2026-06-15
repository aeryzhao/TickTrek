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
const API_URL = '/api'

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
  <div class="progress-task-card" :class="{ completed: isCompleted }">
    <div class="task-header">
      <div class="task-heading">
        <span class="task-type">进度任务</span>
        <h3>{{ title }}</h3>
      </div>
      <span class="status" :class="{ completed: isCompleted }">
        {{ isCompleted ? '已完成' : progressPercentage + '%' }}
      </span>
    </div>
    
    <div class="task-body">
      <div class="summary-panel">
        <div>
          <span class="summary-label">当前页数</span>
          <div class="summary-value">
            <strong>{{ currentPage }}</strong>
            <span>/ {{ totalPages }}</span>
          </div>
        </div>
        <div class="summary-side">
          <strong>{{ progressPercentage }}%</strong>
          <span>{{ totalPages }} 页总量</span>
        </div>
      </div>

      <div class="progress-bar-container">
        <div class="progress-caption">
          <span>完成比例</span>
          <span>{{ progressPercentage }}%</span>
        </div>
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
          <div class="page-input-wrapper">
            <span class="page-input-label">当前进度</span>
          <input 
            type="number" 
            :value="currentPage" 
            @input="updateCurrentPage" 
            class="page-input"
            :max="totalPages"
            min="0"
            :disabled="isLoading"
          />
          </div>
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
            class="action-btn"
        >
          重置
        </button>
        <button 
          @click="$emit('edit-task', props.id)" 
          :disabled="isLoading" 
            class="action-btn action-btn-primary"
        >
          编辑
        </button>
        <button 
          @click="$emit('delete-task', props.id)" 
          :disabled="isLoading" 
            class="action-btn action-btn-danger"
        >
          删除
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.progress-task-card {
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid rgba(148, 163, 184, 0.24);
  border-radius: 24px;
  padding: 22px;
  width: 100%;
  box-shadow: 0 16px 38px rgba(15, 23, 42, 0.08);
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}

.progress-task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 22px 44px rgba(15, 23, 42, 0.12);
}

.progress-task-card.completed {
  border-color: rgba(16, 185, 129, 0.26);
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 20px;
}

.task-heading {
  min-width: 0;
}

.task-type {
  display: inline-flex;
  align-items: center;
  padding: 6px 10px;
  border-radius: 999px;
  margin-bottom: 10px;
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: #047857;
  background: rgba(16, 185, 129, 0.12);
}

.task-header h3 {
  margin: 0;
  font-size: 1.25rem;
  line-height: 1.3;
  color: #0f172a;
}

.status {
  flex-shrink: 0;
  font-size: 0.82rem;
  font-weight: 700;
  padding: 8px 12px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.16);
  color: #475569;
  min-width: 62px;
  text-align: center;
}

.status.completed {
  background: rgba(16, 185, 129, 0.14);
  color: #047857;
}

.task-body {
  margin-bottom: 20px;
}

.summary-panel {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 18px;
  margin-bottom: 16px;
  border-radius: 18px;
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.1), rgba(16, 185, 129, 0.03));
}

.summary-label {
  display: block;
  margin-bottom: 8px;
  font-size: 0.82rem;
  color: #64748b;
}

.summary-value {
  display: flex;
  align-items: baseline;
  gap: 6px;
  color: #475569;
}

.summary-value strong {
  font-size: 1.9rem;
  line-height: 1;
  color: #065f46;
}

.summary-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 4px;
  color: #64748b;
  font-size: 0.82rem;
}

.summary-side strong {
  font-size: 1.3rem;
  line-height: 1;
  color: #047857;
}

.progress-bar-container {
  margin-bottom: 18px;
}

.progress-caption {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 0.82rem;
  color: #64748b;
}

.progress-bar {
  height: 12px;
  background: rgba(148, 163, 184, 0.16);
  border-radius: 999px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(135deg, #10b981, #14b8a6);
  border-radius: 999px;
  transition: width 0.3s ease;
}

.progress-fill.completed {
  background: linear-gradient(135deg, #059669, #10b981);
}

.page-counter {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.page-input-group {
  display: flex;
  align-items: center;
  gap: 12px;
}

.page-btn {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.35rem;
  padding: 0;
  border: 1px solid rgba(16, 185, 129, 0.16);
  background: #ffffff;
  color: #047857;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease;
}

.page-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  background: rgba(16, 185, 129, 0.06);
  border-color: rgba(16, 185, 129, 0.24);
}

.page-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.page-input-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.page-input-label {
  font-size: 0.78rem;
  color: #64748b;
}

.page-input {
  width: 100%;
  background: rgba(248, 250, 252, 0.92);
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 14px;
  padding: 12px 14px;
  color: #0f172a;
  text-align: center;
  font-size: 1.1rem;
  font-weight: 700;
}

.page-input:focus {
  outline: none;
  border-color: rgba(16, 185, 129, 0.4);
  box-shadow: 0 0 0 4px rgba(16, 185, 129, 0.12);
}

.page-total {
  text-align: right;
  font-size: 0.84rem;
  color: #64748b;
}

.task-footer {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  gap: 16px;
  padding-top: 18px;
  border-top: 1px solid rgba(148, 163, 184, 0.18);
}

.time-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
  font-size: 0.74rem;
  color: #64748b;
  line-height: 1.3;
}

.time-created,
.time-updated {
  white-space: normal;
}

.action-buttons {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}

.action-btn {
  min-height: 38px;
  padding: 0 14px;
  border-radius: 999px;
  border: 1px solid rgba(148, 163, 184, 0.28);
  background: #ffffff;
  color: #475569;
  font-size: 0.84rem;
  font-weight: 600;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease, color 0.2s ease;
}

.action-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  border-color: rgba(16, 185, 129, 0.24);
  color: #065f46;
}

.action-btn-primary {
  background: rgba(16, 185, 129, 0.08);
  color: #047857;
  border-color: rgba(16, 185, 129, 0.16);
}

.action-btn-danger {
  background: rgba(239, 68, 68, 0.08);
  color: #dc2626;
  border-color: rgba(239, 68, 68, 0.14);
}

.action-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.error-message {
  color: #dc2626;
  font-size: 0.8rem;
  margin-top: 12px;
  text-align: center;
  padding: 10px 12px;
  background: rgba(239, 68, 68, 0.1);
  border-radius: 12px;
}

.loading-indicator {
  color: #047857;
  font-size: 0.8rem;
  margin-top: 12px;
  text-align: center;
  font-weight: 600;
}

@media (max-width: 640px) {
  .progress-task-card {
    padding: 18px;
  }

  .summary-panel,
  .task-footer,
  .page-input-group {
    flex-direction: column;
    align-items: stretch;
  }

  .summary-side,
  .action-buttons {
    align-items: flex-start;
    justify-content: flex-start;
  }
}
</style>
