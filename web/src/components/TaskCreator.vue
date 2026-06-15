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
const API_URL = '/api'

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
  <div v-if="isVisible" class="modal-overlay" @click.self="closeModal">
    <div class="modal-container">
      <div class="modal-header">
        <div class="modal-copy">
          <span class="modal-kicker">New Task</span>
          <h2>创建新任务</h2>
          <p>选择适合的任务类型，让习惯追踪和长期目标都保持清晰可见。</p>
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
            placeholder="例如：晨跑 20 分钟"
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
            {{ taskForm.type === 'checkin' ? '用于记录完成次数，比如每周运动 4 次。' : '用于记录总量，比如阅读 300 页或完成 12 个章节。' }}
          </p>
        </div>

        <div class="modal-footer">
          <button @click="closeModal" type="button" class="cancel-btn" :disabled="isLoading">取消</button>
          <button type="submit" class="submit-btn" :disabled="isLoading">
            {{ isLoading ? '创建中...' : '创建任务' }}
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
  box-shadow: 0 28px 64px rgba(15, 23, 42, 0.24);
  overflow: hidden;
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
  background: rgba(99, 102, 241, 0.1);
  color: #4338ca;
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
  background: rgba(99, 102, 241, 0.08);
  color: #4338ca;
  transform: translateY(-1px);
}

.task-form {
  padding: 22px 28px 28px;
}

.form-group {
  margin-bottom: 20px;
}

label {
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
  color: #0f172a;
  font-size: 1rem;
  transition: border-color 0.2s ease, box-shadow 0.2s ease, background 0.2s ease;
}

.form-input:focus,
.form-select:focus {
  outline: none;
  border-color: rgba(99, 102, 241, 0.4);
  box-shadow: 0 0 0 4px rgba(99, 102, 241, 0.12);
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
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(248, 250, 252, 0.92);
  border: 1px solid rgba(148, 163, 184, 0.22);
  border-radius: 14px;
  color: #334155;
  font-size: 1.2rem;
  transition: transform 0.2s ease, border-color 0.2s ease, background 0.2s ease;
}

.target-btn:hover:not(:disabled) {
  background: rgba(99, 102, 241, 0.08);
  border-color: rgba(99, 102, 241, 0.24);
  transform: translateY(-1px);
}

.target-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.target-input {
  flex: 1;
  text-align: center;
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

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  margin-top: 28px;
}

.cancel-btn,
.submit-btn {
  min-height: 46px;
  padding: 0 18px;
  border-radius: 999px;
  font-size: 0.96rem;
  font-weight: 700;
  transition: transform 0.2s ease, background 0.2s ease, box-shadow 0.2s ease, color 0.2s ease;
}

.cancel-btn {
  background: rgba(248, 250, 252, 0.96);
  border: 1px solid rgba(148, 163, 184, 0.22);
  color: #475569;
}

.cancel-btn:hover {
  background: rgba(99, 102, 241, 0.08);
  color: #4338ca;
  transform: translateY(-1px);
}

.submit-btn {
  background: linear-gradient(135deg, #6366f1, #4f46e5);
  border: none;
  color: #ffffff;
  box-shadow: 0 16px 28px rgba(79, 70, 229, 0.24);
}

.submit-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 20px 34px rgba(79, 70, 229, 0.28);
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

  .modal-footer {
    flex-direction: column-reverse;
  }

  .cancel-btn,
  .submit-btn {
    width: 100%;
  }
}
</style>
