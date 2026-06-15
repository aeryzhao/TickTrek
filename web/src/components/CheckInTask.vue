<script setup>
import { ref, watch, computed } from 'vue'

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
const API_URL = '/api'

// 当前打卡次数
const count = ref(props.initialProgress || 0)

// 是否已完成目标
const isCompleted = ref(count.value >= props.target)

// 加载状态
const isLoading = ref(false)

// 错误信息
const errorMessage = ref('')

const progressPercentage = computed(() => Math.min(Math.round((count.value / props.target) * 100), 100))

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
  <div class="task-card" :class="{ completed: isCompleted }">
    <div class="task-header">
      <div class="task-heading">
        <span class="task-type">打卡任务</span>
        <h3>{{ title }}</h3>
      </div>
      <span class="status" :class="{ completed: isCompleted }">
        {{ isCompleted ? '已完成' : '进行中' }}
      </span>
    </div>
    
    <div class="task-body">
      <div class="summary-panel">
        <div>
          <span class="summary-label">完成次数</span>
          <div class="count-display">
            <span class="count">{{ count }}</span>
            <span class="separator">/</span>
            <span class="target">{{ target }}</span>
          </div>
        </div>
        <div class="summary-side">
          <strong>{{ progressPercentage }}%</strong>
          <span>{{ target }} 次目标</span>
        </div>
      </div>

      <div class="counter">
        <button 
          @click="decrement" 
          :disabled="count <= 0 || isLoading" 
          class="counter-btn"
        >
          -
        </button>
        <div class="counter-copy">
          <span class="counter-title">快速调整</span>
          <span class="counter-hint">点击按钮即可同步更新当前进度</span>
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
        <div class="progress-caption">
          <span>当前进度</span>
          <span>{{ progressPercentage }}%</span>
        </div>
        <div class="progress-bar">
          <div 
            class="progress-fill" 
            :style="{ width: `${progressPercentage}%` }"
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
.task-card {
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid rgba(148, 163, 184, 0.24);
  border-radius: 24px;
  padding: 22px;
  width: 100%;
  box-shadow: 0 16px 38px rgba(15, 23, 42, 0.08);
  transition: transform 0.2s ease, box-shadow 0.2s ease, border-color 0.2s ease;
}

.task-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 22px 44px rgba(15, 23, 42, 0.12);
}

.task-card.completed {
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
  color: #4338ca;
  background: rgba(99, 102, 241, 0.1);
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
  margin-bottom: 14px;
  border-radius: 18px;
  background: linear-gradient(135deg, rgba(99, 102, 241, 0.08), rgba(99, 102, 241, 0.03));
}

.summary-label {
  display: block;
  margin-bottom: 8px;
  font-size: 0.82rem;
  color: #64748b;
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
  color: #312e81;
}

.counter {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-bottom: 14px;
}

.counter-btn {
  width: 44px;
  height: 44px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.35rem;
  padding: 0;
  border: 1px solid rgba(99, 102, 241, 0.12);
  background: #ffffff;
  color: #312e81;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease;
}

.counter-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  background: rgba(99, 102, 241, 0.06);
  border-color: rgba(99, 102, 241, 0.22);
}

.counter-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.count-display {
  display: flex;
  align-items: center;
  font-size: 1.9rem;
  gap: 8px;
}

.counter-copy {
  display: flex;
  flex: 1;
  min-width: 0;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 4px;
}

.counter-title {
  font-size: 0.92rem;
  font-weight: 700;
  color: #0f172a;
}

.counter-hint {
  font-size: 0.78rem;
  color: #64748b;
}

.count {
  font-weight: 700;
  color: #312e81;
}

.separator {
  color: #94a3b8;
}

.target {
  color: #475569;
}

.progress-indicator {
  margin-top: 8px;
}

.progress-caption {
  display: flex;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 0.82rem;
  color: #64748b;
}

.progress-bar {
  height: 10px;
  background: rgba(148, 163, 184, 0.16);
  border-radius: 999px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(135deg, #6366f1, #8b5cf6);
  border-radius: 999px;
  transition: width 0.3s ease;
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
  border-color: rgba(99, 102, 241, 0.24);
  color: #312e81;
}

.action-btn-primary {
  background: rgba(99, 102, 241, 0.08);
  color: #4338ca;
  border-color: rgba(99, 102, 241, 0.16);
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
  color: #4338ca;
  font-size: 0.8rem;
  margin-top: 12px;
  text-align: center;
  font-weight: 600;
}

@media (max-width: 640px) {
  .task-card {
    padding: 18px;
  }

  .summary-panel,
  .task-footer {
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
