<script setup>
import { ref, onMounted } from 'vue'
import CheckInTask from './components/CheckInTask.vue'
import ProgressTask from './components/ProgressTask.vue'
import TaskCreator from './components/TaskCreator.vue'
import TaskEditor from './components/TaskEditor.vue'

// API基础URL
const API_URL = 'http://localhost:8080/api'

// 任务列表
const checkinTasks = ref([])
const progressTasks = ref([])

// 加载状态
const isLoading = ref(false)

// 错误信息
const errorMessage = ref('')

// 获取任务列表
async function fetchTasks() {
  try {
    isLoading.value = true
    errorMessage.value = ''
    
    // 获取所有任务
    const response = await fetch(`${API_URL}/tasks/`)
    
    if (!response.ok) {
      throw new Error('获取任务列表失败')
    }
    
    const tasks = await response.json()
    
    // 分类任务
    checkinTasks.value = tasks
      .filter(task => task.type === 'checkin')
      .map(task => ({
        id: task.id,
        title: task.title,
        target: task.target,
        initialProgress: task.progress,
        createdAt: task.created_at,
        updatedAt: task.updated_at
      }))
    
    progressTasks.value = tasks
      .filter(task => task.type === 'progress')
      .map(task => ({
        id: task.id,
        title: task.title,
        totalPages: task.target,
        initialProgress: task.progress,
        createdAt: task.created_at,
        updatedAt: task.updated_at
      }))
  } catch (error) {
    console.error('获取任务列表出错:', error)
    errorMessage.value = error.message || '获取任务列表失败，请刷新页面重试'
  } finally {
    isLoading.value = false
  }
}

// 组件挂载时获取任务列表
onMounted(() => {
  fetchTasks()
})

// 组件引用
const taskCreator = ref(null)
const taskEditor = ref(null)

// 当前编辑的任务信息
const currentEditTask = ref({
  id: 0,
  title: '',
  type: 'checkin',
  target: 1
})

// 打开创建任务弹窗
function openTaskCreator() {
  taskCreator.value.openModal()
}

// 创建新任务
function createTask(newTask) {
  // 获取当前时间作为创建和更新时间
  const now = new Date().toISOString()
  
  if (newTask.type === 'checkin') {
    // 创建打卡任务
    checkinTasks.value.push({
      id: newTask.id,
      title: newTask.title,
      target: newTask.target,
      initialProgress: 0,
      createdAt: newTask.created_at || now,
      updatedAt: newTask.updated_at || now
    })
  } else {
    // 创建进度任务
    progressTasks.value.push({
      id: newTask.id,
      title: newTask.title,
      totalPages: newTask.target,
      initialProgress: 0,
      createdAt: newTask.created_at || now,
      updatedAt: newTask.updated_at || now
    })
  }
}

// 删除任务
async function deleteTask(taskId) {
  try {
    const response = await fetch(`${API_URL}/tasks/${taskId}`, {
      method: 'DELETE',
      mode: 'cors',
      credentials: 'include'
    })
    
    if (!response.ok) {
      throw new Error('删除任务失败')
    }
    
    // 从本地任务列表中移除
    checkinTasks.value = checkinTasks.value.filter(task => task.id !== taskId)
    progressTasks.value = progressTasks.value.filter(task => task.id !== taskId)
    
    console.log(`任务 ${taskId} 已删除`)
  } catch (error) {
    console.error('删除任务出错:', error)
    errorMessage.value = error.message || '删除任务失败，请重试'
  }
}

// 编辑任务
function editTask(taskId) {
  // 查找要编辑的任务
  const checkinTask = checkinTasks.value.find(task => task.id === taskId)
  const progressTask = progressTasks.value.find(task => task.id === taskId)
  
  // 设置当前编辑的任务信息
  if (checkinTask) {
    currentEditTask.value = {
      id: checkinTask.id,
      title: checkinTask.title,
      type: 'checkin',
      target: checkinTask.target
    }
  } else if (progressTask) {
    currentEditTask.value = {
      id: progressTask.id,
      title: progressTask.title,
      type: 'progress',
      target: progressTask.totalPages
    }
  }
  
  // 打开编辑模态框
  taskEditor.value.openModal()
}

// 更新任务
function updateTask(updatedTask) {
  // 更新本地任务列表
  if (updatedTask.type === 'checkin') {
    // 更新打卡任务
    const index = checkinTasks.value.findIndex(task => task.id === updatedTask.id)
    if (index !== -1) {
      checkinTasks.value[index] = {
        ...checkinTasks.value[index],
        title: updatedTask.title,
        target: updatedTask.target,
        updatedAt: updatedTask.updated_at || new Date().toISOString()
      }
    }
  } else {
    // 更新进度任务
    const index = progressTasks.value.findIndex(task => task.id === updatedTask.id)
    if (index !== -1) {
      progressTasks.value[index] = {
        ...progressTasks.value[index],
        title: updatedTask.title,
        totalPages: updatedTask.target,
        updatedAt: updatedTask.updated_at || new Date().toISOString()
      }
    }
  }
}
</script>

<template>
  <div class="app-container">
    <header class="app-header">
      <h1 class="app-title">TickTrek - 任务追踪</h1>
    </header>
    
    <!-- 创建任务按钮 -->
    <div class="create-task-container">
      <TaskCreator 
        ref="taskCreator"
        @create-task="createTask"
      />
      <TaskEditor
        ref="taskEditor"
        :task-id="currentEditTask.id"
        :task-title="currentEditTask.title"
        :task-type="currentEditTask.type"
        :task-target="currentEditTask.target"
        @update-task="updateTask"
      />
      <button @click="openTaskCreator" class="create-btn">
        <span class="plus-icon">+</span>
        <span>创建任务</span>
      </button>
    </div>
    
    <main class="app-main">
      <!-- 加载状态 -->
      <div v-if="isLoading" class="loading-state">
        <div class="loading-spinner"></div>
        <p>加载任务中...</p>
      </div>
      
      <!-- 错误信息 -->
      <div v-if="errorMessage && !isLoading" class="error-state">
        <p>{{ errorMessage }}</p>
        <button @click="fetchTasks" class="retry-btn">重试</button>
      </div>
      
      <!-- 任务列表 -->
      <template v-if="!isLoading && !errorMessage">
        <section class="task-section">
          <h2 class="section-title">打卡任务</h2>
          <CheckInTask 
            v-for="task in checkinTasks" 
            :key="task.id"
            :id="task.id"
            :title="task.title" 
            :target="task.target" 
            :initial-progress="task.initialProgress"
            :created-at="task.createdAt"
            :updated-at="task.updatedAt"
            @delete-task="deleteTask"
            @edit-task="editTask"
          />
          <div v-if="checkinTasks.length === 0" class="empty-state">
            暂无打卡任务，点击上方"创建任务"按钮添加
          </div>
        </section>
        
        <section class="task-section">
          <h2 class="section-title">进度任务</h2>
          <ProgressTask 
            v-for="task in progressTasks" 
            :key="task.id"
            :id="task.id"
            :title="task.title" 
            :total-pages="task.totalPages" 
            :initial-progress="task.initialProgress"
            :created-at="task.createdAt"
            :updated-at="task.updatedAt"
            @delete-task="deleteTask"
            @edit-task="editTask"
          />
          <div v-if="progressTasks.length === 0" class="empty-state">
            暂无进度任务，点击上方"创建任务"按钮添加
          </div>
        </section>
      </template>
    </main>
  </div>
</template>

<style scoped>
.app-container {
  max-width: 900px;
  margin: 0 auto;
  padding: 2rem;
}

/* 加载状态样式 */
.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 3rem;
  width: 100%;
  text-align: center;
}

.loading-spinner {
  width: 40px;
  height: 40px;
  border: 3px solid #f3f3f3;
  border-top: 3px solid #646cff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 1rem;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

/* 错误状态样式 */
.error-state {
  background-color: rgba(255, 87, 87, 0.1);
  border: 1px solid #ff5757;
  border-radius: 12px;
  padding: 1.5rem;
  text-align: center;
  color: #ff5757;
  width: 100%;
  max-width: 500px;
  margin: 2rem auto;
}

.retry-btn {
  background-color: #ff5757;
  color: white;
  border: none;
  padding: 0.5rem 1.5rem;
  border-radius: 8px;
  margin-top: 1rem;
  cursor: pointer;
  font-weight: 500;
  transition: background-color 0.3s;
}

.retry-btn:hover {
  background-color: #e04545;
}

.app-header {
  display: flex;
  flex-direction: column;
  align-items: center;
  margin-bottom: 3rem;
  text-align: center;
}

.logo-container {
  display: flex;
  justify-content: center;
  margin-bottom: 1rem;
}

.logo {
  height: 4em;
  padding: 1em;
  will-change: filter;
  transition: filter 300ms;
}

.logo:hover {
  filter: drop-shadow(0 0 2em #646cffaa);
}

.logo.vue:hover {
  filter: drop-shadow(0 0 2em #42b883aa);
}

.app-title {
  font-size: 2.5rem;
  margin: 0.5rem 0;
  background: linear-gradient(45deg, #646cff, #42b883);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.app-main {
  display: flex;
  flex-direction: column;
  gap: 4rem;
}

.task-section {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 1rem;
}

.section-title {
  font-size: 1.8rem;
  margin-bottom: 1rem;
  position: relative;
  padding-bottom: 0.5rem;
}

.section-title::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 50%;
  transform: translateX(-50%);
  width: 60px;
  height: 3px;
  background: linear-gradient(90deg, #646cff, #42b883);
  border-radius: 3px;
}

/* 空状态样式 */
.empty-state {
  background-color: #f5f5f5;
  border-radius: 12px;
  padding: 2rem;
  text-align: center;
  color: #888;
  font-size: 0.9rem;
  width: 100%;
  max-width: 400px;
  margin: 1rem 0;
  border: 1px dashed #ddd;
}

@media (min-width: 768px) {
  .app-main {
    flex-direction: row;
    flex-wrap: wrap;
    justify-content: center;
    gap: 4rem;
  }
  
  .task-section {
    flex: 1;
    min-width: 400px;
    max-width: 500px;
  }
}
</style>
