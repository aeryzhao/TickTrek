<script setup>
import { ref } from 'vue'

// 定义事件
const emit = defineEmits(['create-task', 'cancel'])

// 弹窗显示状态
const isVisible = ref(false)

// 表单数据
const taskForm = ref({
  title: '',
  type: 'checkin', // 默认为打卡任务类型
  target: 1
})

// 表单验证状态
const formError = ref('')
// 加载状态
const isLoading = ref(false)

// API基础URL
const API_URL = 'http://localhost:8080/api'

// 打开弹窗
function openModal() {
  isVisible.value = true;
  // 重置表单
  taskForm.value = {
    title: '',
    type: 'checkin',
    target: 1
  };
  // 重置错误信息
  formError.value = '';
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
  const newTask = {
    title: taskForm.value.title,
    type: taskForm.value.type,
    target: taskForm.value.target
  }
  
  try {
    // 设置加载状态
    isLoading.value = true
    formError.value = ''
    
    // 发送请求到后端API
    const response = await fetch(`${API_URL}/tasks/`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json'
      },
      body: JSON.stringify(newTask)
    })
    
    if (!response.ok) {
      const errorData = await response.json()
      throw new Error(errorData.error || '创建任务失败')
    }
    
    const createdTask = await response.json()
    
    // 发送创建事件到父组件
    emit('create-task', createdTask)
    
    // 关闭弹窗
    closeModal()
  } catch (error) {
    // 显示错误信息
    formError.value = error.message || '创建任务失败，请稍后重试'
    console.error('创建任务出错:', error)
  } finally {
    // 重置加载状态
    isLoading.value = false
  }
}

// 这里不需要重复暴露方法
</script>

<template>
  <!-- 弹窗遮罩 -->
  <div v-if="isVisible" class="modal-overlay" @click="closeModal"></div>
  
  <!-- 弹窗内容 -->
  <div v-if="isVisible" class="modal-container" @click.stop>
    <div class="modal-header">
      <h2>创建新任务</h2>
      <button @click="closeModal" class="close-btn">&times;</button>
    </div>
    
    <div class="modal-body">
      <form @submit.prevent="submitForm">
        <!-- 错误提示 -->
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
      </form>
    </div>
    
    <div class="modal-footer">
      <button @click="closeModal" class="cancel-btn" :disabled="isLoading">取消</button>
      <button @click="submitForm" class="submit-btn" :disabled="isLoading">
        {{ isLoading ? '创建中...' : '创建' }}
      </button>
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
  z-index: 100;
  backdrop-filter: blur(2px);
}

.modal-container {
  position: fixed;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  background-color: #ffffff;
  border-radius: 12px;
  width: 90%;
  max-width: 500px;
  z-index: 101;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.2);
  overflow: hidden;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e0e0e0;
}

.modal-header h2 {
  margin: 0;
  font-size: 1.5rem;
  color: #333;
}

.close-btn {
  background: transparent;
  border: none;
  color: #888;
  font-size: 1.5rem;
  cursor: pointer;
  padding: 0;
  line-height: 1;
}

.close-btn:hover {
  color: #fff;
}

.modal-body {
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

label {
  display: block;
  margin-bottom: 0.5rem;
  font-size: 0.9rem;
  color: #666;
}

.form-input,
.form-select {
  width: 100%;
  padding: 0.75rem;
  background-color: #f5f5f5;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  color: #333;
  font-size: 1rem;
  transition: border-color 0.3s;
}

.form-input:focus,
.form-select:focus {
  border-color: #646cff;
  outline: none;
}

.target-input-group {
  display: flex;
  align-items: center;
}

.target-btn {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: #f5f5f5;
  border: 1px solid #e0e0e0;
  color: #333;
  font-size: 1.2rem;
  cursor: pointer;
}

.target-btn:first-child {
  border-radius: 8px 0 0 8px;
}

.target-btn:last-child {
  border-radius: 0 8px 8px 0;
}

.target-btn:hover:not(:disabled) {
  background-color: #e9e9e9;
}

.target-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.target-input {
  flex: 1;
  text-align: center;
  border-radius: 0;
  border-left: none;
  border-right: none;
}

.form-error {
  background-color: rgba(255, 87, 87, 0.2);
  color: #ff5757;
  padding: 0.75rem;
  border-radius: 8px;
  margin-bottom: 1.5rem;
  font-size: 0.9rem;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  padding: 1.5rem;
  border-top: 1px solid #e0e0e0;
}

.cancel-btn,
.submit-btn {
  padding: 0.75rem 1.5rem;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s;
}

.cancel-btn {
  background-color: transparent;
  border: 1px solid #d0d0d0;
  color: #666;
}

.cancel-btn:hover {
  background-color: #e9e9e9;
  color: #333;
}

.submit-btn {
  background-color: #646cff;
  border: none;
  color: white;
}

.submit-btn:hover {
  background-color: #535bf2;
}
</style>