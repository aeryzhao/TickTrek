<script setup>
import { ref } from 'vue'

// 定义事件
const emit = defineEmits(['update-task', 'cancel'])

// 接收props
const props = defineProps({
  taskId: {
    type: Number,
    required: true
  },
  taskTitle: {
    type: String,
    default: ''
  },
  taskType: {
    type: String,
    default: 'checkin'
  },
  taskTarget: {
    type: Number,
    default: 1
  }
})

// 弹窗显示状态
const isVisible = ref(false)

// 表单数据
const taskForm = ref({
  title: '',
  type: 'checkin',
  target: 1
})

// 表单验证状态
const formError = ref('')
// 加载状态
const isLoading = ref(false)

// API基础URL
const API_URL = '/api'

// 打开弹窗并填充数据
function openModal() {
  isVisible.value = true
  // 填充表单数据
  taskForm.value = {
    title: props.taskTitle,
    type: props.taskType,
    target: props.taskTarget
  }
  // 重置错误信息
  formError.value = ''
}

// 暴露方法给父组件
defineExpose({
  openModal
})

// 关闭弹窗
function closeModal() {
  isVisible.value = false
  emit('cancel')
}

// 增加目标数
function incrementTarget() {
  taskForm.value.target++
}

// 减少目标数
function decrementTarget() {
  if (taskForm.value.target > 1) {
    taskForm.value.target--
  }
}

// 更新目标数
function updateTarget(event) {
  const value = parseInt(event.target.value)
  if (!isNaN(value) && value > 0) {
    taskForm.value.target = value
  } else {
    taskForm.value.target = 1
  }
}

// 提交表单
async function submitForm() {
  // 表单验证
  if (!taskForm.value.title.trim()) {
    formError.value = '请输入任务名称'
    return
  }
  
  // 创建任务对象
  const updatedTask = {
    title: taskForm.value.title,
    type: taskForm.value.type,
    target: taskForm.value.target
  }
  
  try {
    // 设置加载状态
    isLoading.value = true
    formError.value = ''
    
    // 发送请求到后端API
    const response = await fetch(`${API_URL}/tasks/${props.taskId}`, {
      method: 'PUT',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(updatedTask),
      mode: 'cors',
      credentials: 'include'
    })
    
    if (!response.ok) {
      const errorText = await response.text()
      throw new Error(`更新任务失败: ${response.status} ${errorText || ''}`)
    }
    
    // 获取响应数据
    const data = await response.json()
    
    // 关闭弹窗
    closeModal()
    
    // 触发事件通知父组件
    emit('update-task', {
      id: props.taskId,
      ...data
    })
  } catch (error) {
    console.error('更新任务出错:', error)
    formError.value = error.message || '更新任务失败，请重试'
  } finally {
    isLoading.value = false
  }
}
</script>

<template>
  <div v-if="isVisible" class="modal-overlay" @click.self="closeModal">
    <div class="modal-container">
      <div class="modal-header">
        <div class="modal-copy">
          <span class="modal-kicker">Edit Task</span>
          <h2>编辑任务</h2>
          <p>调整标题、类型或目标值，让当前计划继续贴合你的执行节奏。</p>
        </div>
        <button @click="closeModal" class="close-btn" aria-label="关闭弹窗">&times;</button>
      </div>
      
      <form @submit.prevent="submitForm" class="task-form">
        <div v-if="formError" class="form-error">
          {{ formError }}
        </div>
        
        <div class="form-group">
          <label for="task-title">任务名称</label>
          <input 
            type="text" 
            id="task-title" 
            v-model="taskForm.title" 
            placeholder="例如：阅读《设计心理学》"
            class="form-input"
            autofocus
          />
        </div>
        
        <div class="form-group">
          <label for="task-type">任务类型</label>
          <select id="task-type" v-model="taskForm.type" class="form-select">
            <option value="checkin">打卡任务（次数累计）</option>
            <option value="progress">进度任务（目标推进）</option>
          </select>
        </div>
        
        <div class="form-group">
          <label for="task-target">
            {{ taskForm.type === 'checkin' ? '目标次数' : '总页数 / 总进度' }}
          </label>
          <div class="target-input-group">
            <button 
              type="button" 
              @click="decrementTarget" 
              :disabled="taskForm.target <= 1"
              class="target-btn"
            >
              -
            </button>
            <input 
              type="number" 
              id="task-target" 
              v-model="taskForm.target" 
              @input="updateTarget"
              min="1"
              class="target-input"
            />
            <button 
              type="button" 
              @click="incrementTarget"
              class="target-btn"
            >
              +
            </button>
          </div>
          <p class="field-hint">
            {{ taskForm.type === 'checkin' ? '更适合按完成次数累计，例如每周写作 3 次。' : '更适合按总量推进，例如课程 20 节或项目 10 个阶段。' }}
          </p>
        </div>
        
        <div class="form-actions">
          <button 
            type="button" 
            @click="closeModal" 
            class="cancel-btn"
            :disabled="isLoading"
          >
            取消
          </button>
          <button 
            type="submit" 
            class="submit-btn" 
            :disabled="isLoading"
          >
            {{ isLoading ? '更新中...' : '保存更改' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(15, 23, 42, 0.45);
  z-index: 1000;
  backdrop-filter: blur(14px);
}

.modal-container {
  width: min(100%, 540px);
  max-width: 500px;
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid rgba(255, 255, 255, 0.35);
  border-radius: 28px;
  max-height: min(92vh, 760px);
  overflow-y: auto;
  box-shadow: 0 28px 64px rgba(15, 23, 42, 0.24);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 18px;
  padding: 28px 28px 22px;
  border-bottom: 1px solid rgba(148, 163, 184, 0.18);
}

.modal-copy h2 {
  margin: 0;
  font-size: 1.7rem;
  color: #0f172a;
}

.modal-copy p {
  margin: 10px 0 0;
  color: #64748b;
  font-size: 0.95rem;
  line-height: 1.6;
}

.modal-kicker {
  display: inline-flex;
  margin-bottom: 10px;
  padding: 6px 10px;
  border-radius: 999px;
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
  font-size: 0.72rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.close-btn {
  flex-shrink: 0;
  width: 40px;
  height: 40px;
  border-radius: 12px;
  border: 1px solid rgba(148, 163, 184, 0.2);
  background: rgba(248, 250, 252, 0.9);
  color: #64748b;
  font-size: 1.4rem;
  line-height: 1;
  transition: background 0.2s ease, color 0.2s ease, transform 0.2s ease;
}

.close-btn:hover {
  background: rgba(16, 185, 129, 0.08);
  color: #047857;
  transform: translateY(-1px);
}

.task-form {
  padding: 22px 28px 28px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-size: 0.88rem;
  font-weight: 600;
  color: #334155;
}

.form-input,
.form-select {
  width: 100%;
  padding: 14px 16px;
  background: rgba(248, 250, 252, 0.92);
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 16px;
  font-size: 1rem;
  color: #0f172a;
  transition: border-color 0.2s ease, box-shadow 0.2s ease, background 0.2s ease;
}

.form-input:focus,
.form-select:focus {
  outline: none;
  border-color: rgba(16, 185, 129, 0.36);
  box-shadow: 0 0 0 4px rgba(16, 185, 129, 0.12);
  background: #ffffff;
}

.target-input-group {
  display: flex;
  align-items: center;
  gap: 10px;
}

.target-btn {
  width: 46px;
  height: 46px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.2rem;
  padding: 0;
  background: rgba(248, 250, 252, 0.92);
  border: 1px solid rgba(148, 163, 184, 0.22);
  color: #334155;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease;
}

.target-btn:hover:not(:disabled) {
  background: rgba(16, 185, 129, 0.08);
  border-color: rgba(16, 185, 129, 0.24);
  transform: translateY(-1px);
}

.target-input {
  flex: 1;
  text-align: center;
  margin: 0;
  font-weight: 700;
}

.field-hint {
  margin: 10px 4px 0;
  font-size: 0.82rem;
  color: #64748b;
}

.form-error {
  background: rgba(239, 68, 68, 0.1);
  color: #dc2626;
  padding: 12px 14px;
  border-radius: 14px;
  margin-bottom: 18px;
  font-size: 0.9rem;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 28px;
}

.cancel-btn {
  min-height: 46px;
  padding: 0 18px;
  border-radius: 999px;
  background: rgba(248, 250, 252, 0.96);
  color: #475569;
  border: 1px solid rgba(148, 163, 184, 0.22);
  font-size: 0.96rem;
  font-weight: 700;
  transition: transform 0.2s ease, background 0.2s ease, color 0.2s ease;
}

.submit-btn {
  min-height: 46px;
  padding: 0 18px;
  border-radius: 999px;
  background: linear-gradient(135deg, #10b981, #0f766e);
  color: #ffffff;
  border: none;
  font-size: 0.96rem;
  font-weight: 700;
  box-shadow: 0 16px 28px rgba(15, 118, 110, 0.24);
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.submit-btn:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 20px 34px rgba(15, 118, 110, 0.28);
}

.cancel-btn:hover:not(:disabled) {
  background: rgba(16, 185, 129, 0.08);
  color: #047857;
  transform: translateY(-1px);
}

.submit-btn:disabled,
.cancel-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
  box-shadow: none;
}

@media (max-width: 640px) {
  .modal-overlay {
    padding: 14px;
  }

  .modal-header,
  .task-form {
    padding-left: 20px;
    padding-right: 20px;
  }

  .form-actions {
    flex-direction: column-reverse;
  }

  .cancel-btn,
  .submit-btn {
    width: 100%;
  }
}
</style>
