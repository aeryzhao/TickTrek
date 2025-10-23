<script setup>
import { ref, watch } from 'vue'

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
const API_URL = 'http://localhost:8080/api'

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
  <!-- 编辑任务弹窗 -->
  <div v-if="isVisible" class="modal-overlay" @click.self="closeModal">
    <div class="modal-container">
      <div class="modal-header">
        <h2>编辑任务</h2>
        <button @click="closeModal" class="close-btn">&times;</button>
      </div>
      
      <form @submit.prevent="submitForm" class="task-form">
        <!-- 表单错误信息 -->
        <div v-if="formError" class="form-error">
          {{ formError }}
        </div>
        
        <!-- 任务名称 -->
        <div class="form-group">
          <label for="task-title">任务名称</label>
          <input 
            type="text" 
            id="task-title" 
            v-model="taskForm.title" 
            placeholder="请输入任务名称"
            class="form-input"
            autofocus
          />
        </div>
        
        <!-- 任务类型 -->
        <div class="form-group">
          <label for="task-type">任务类型</label>
          <select id="task-type" v-model="taskForm.type" class="form-select">
            <option value="checkin">打卡任务（次数）</option>
            <option value="progress">进度任务（进度条）</option>
          </select>
        </div>
        
        <!-- 目标数值 -->
        <div class="form-group">
          <label for="task-target">
            {{ taskForm.type === 'checkin' ? '目标次数' : '总页数/总进度' }}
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
        </div>
        
        <!-- 表单按钮 -->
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
            {{ isLoading ? '更新中...' : '确认更新' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<style scoped>
/* 弹窗样式 */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal-container {
  background-color: white;
  border-radius: 12px;
  width: 90%;
  max-width: 500px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1rem 1.5rem;
  border-bottom: 1px solid #eee;
}

.modal-header h2 {
  margin: 0;
  font-size: 1.5rem;
  color: #333;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #666;
}

/* 表单样式 */
.task-form {
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
  color: #333;
}

.form-input, .form-select {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 8px;
  font-size: 1rem;
}

.form-input:focus, .form-select:focus {
  outline: none;
  border-color: #646cff;
}

.target-input-group {
  display: flex;
  align-items: center;
}

.target-btn {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.2rem;
  padding: 0;
  background-color: #e9e9e9;
  border: none;
}

.target-input {
  flex: 1;
  text-align: center;
  margin: 0 0.5rem;
}

.form-error {
  background-color: #ffebee;
  color: #d32f2f;
  padding: 0.75rem;
  border-radius: 8px;
  margin-bottom: 1.5rem;
  font-size: 0.9rem;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
}

.cancel-btn {
  padding: 0.75rem 1.5rem;
  border-radius: 8px;
  background-color: #f5f5f5;
  color: #333;
  border: none;
  font-size: 1rem;
  cursor: pointer;
}

.submit-btn {
  padding: 0.75rem 1.5rem;
  border-radius: 8px;
  background-color: #646cff;
  color: white;
  border: none;
  font-size: 1rem;
  cursor: pointer;
}

.submit-btn:hover:not(:disabled) {
  background-color: #535bf2;
}

.cancel-btn:hover:not(:disabled) {
  background-color: #e0e0e0;
}

.submit-btn:disabled, .cancel-btn:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}
</style>