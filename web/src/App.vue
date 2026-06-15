<script setup>
import { computed, onMounted, ref } from 'vue'
import CheckInTask from './components/CheckInTask.vue'
import ProgressTask from './components/ProgressTask.vue'
import TaskCreator from './components/TaskCreator.vue'
import TaskEditor from './components/TaskEditor.vue'

// API基础URL
const API_URL = '/api'

// 任务列表
const checkinTasks = ref([])
const progressTasks = ref([])

// 加载状态
const isLoading = ref(false)

// 错误信息
const errorMessage = ref('')

const totalTasks = computed(() => checkinTasks.value.length + progressTasks.value.length)
const insightItems = computed(() => [
  {
    label: '全部任务',
    value: totalTasks.value,
    hint: '当前面板中正在追踪的目标数量'
  },
  {
    label: '打卡任务',
    value: checkinTasks.value.length,
    hint: '适合习惯养成与重复执行的事情'
  },
  {
    label: '进度任务',
    value: progressTasks.value.length,
    hint: '适合书籍、课程和长期项目推进'
  }
])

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
  <div class="app-shell">
    <div class="app-container">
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

      <header class="hero-section">
        <div class="hero-copy">
          <span class="eyebrow">Productivity Dashboard</span>
          <h1 class="app-title">TickTrek 任务追踪</h1>
          <p class="hero-description">
            把习惯打卡和阶段进度收纳到同一个清爽面板里，更直观地看到每天的推进节奏。
          </p>
        </div>

        <div class="hero-panel">
          <div class="hero-panel-copy">
            <span class="hero-panel-label">快速开始</span>
            <p>新建一个打卡任务或进度任务，让常规目标和长期计划都保持可视化。</p>
          </div>
          <button @click="openTaskCreator" class="create-btn">
            <span class="plus-icon">+</span>
            <span>创建任务</span>
          </button>
        </div>
      </header>

      <section class="insight-grid">
        <article
          v-for="item in insightItems"
          :key="item.label"
          class="insight-card"
        >
          <span class="insight-label">{{ item.label }}</span>
          <strong class="insight-value">{{ item.value }}</strong>
          <span class="insight-hint">{{ item.hint }}</span>
        </article>
      </section>

      <main class="dashboard-grid">
      <!-- 加载状态 -->
        <div v-if="isLoading" class="loading-state">
          <div class="loading-spinner"></div>
          <p>加载任务中...</p>
        </div>
      
      <!-- 错误信息 -->
        <div v-if="errorMessage && !isLoading" class="error-state">
          <p>{{ errorMessage }}</p>
          <button @click="fetchTasks" class="retry-btn">重新加载</button>
        </div>
      
      <!-- 任务列表 -->
        <template v-if="!isLoading && !errorMessage">
          <section class="task-section">
            <div class="section-heading">
              <div>
                <span class="section-kicker">Habits</span>
                <h2 class="section-title">打卡任务</h2>
                <p class="section-description">适合日常习惯、重复练习和需要累计完成次数的目标。</p>
              </div>
              <span class="section-count">{{ checkinTasks.length }}</span>
            </div>

            <div class="task-list">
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
                <span class="empty-icon">1</span>
                <strong>还没有打卡任务</strong>
                <p>先创建一个重复型目标，例如喝水、运动或背单词。</p>
              </div>
            </div>
          </section>
        
          <section class="task-section">
            <div class="section-heading">
              <div>
                <span class="section-kicker section-kicker-progress">Progress</span>
                <h2 class="section-title">进度任务</h2>
                <p class="section-description">适合阅读、课程、项目推进这类有明确终点的长期事项。</p>
              </div>
              <span class="section-count">{{ progressTasks.length }}</span>
            </div>

            <div class="task-list">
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
                <span class="empty-icon">2</span>
                <strong>还没有进度任务</strong>
                <p>创建一个带总量的目标，让里程碑与完成比例一眼可见。</p>
              </div>
            </div>
          </section>
        </template>
      </main>
    </div>
  </div>
</template>

<style scoped>
.app-shell {
  padding: 32px 20px 56px;
}

.app-container {
  max-width: 1240px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.loading-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 64px 24px;
  width: 100%;
  text-align: center;
  border-radius: var(--radius-xl);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  backdrop-filter: blur(18px);
  box-shadow: var(--shadow-sm);
}

.loading-spinner {
  width: 44px;
  height: 44px;
  border: 4px solid rgba(99, 102, 241, 0.14);
  border-top: 4px solid var(--color-primary);
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 16px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.error-state {
  background: rgba(255, 255, 255, 0.84);
  border: 1px solid rgba(239, 68, 68, 0.24);
  border-radius: var(--radius-xl);
  padding: 28px;
  text-align: center;
  color: var(--color-danger);
  width: 100%;
  backdrop-filter: blur(18px);
  box-shadow: var(--shadow-sm);
}

.retry-btn {
  background: linear-gradient(135deg, #f97373, #ef4444);
  color: #ffffff;
  border: none;
  padding: 12px 18px;
  border-radius: 999px;
  margin-top: 16px;
  font-weight: 500;
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.retry-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 12px 24px rgba(239, 68, 68, 0.24);
}

.hero-section {
  display: grid;
  grid-template-columns: minmax(0, 1.6fr) minmax(280px, 0.95fr);
  gap: 20px;
  align-items: stretch;
}

.app-title {
  font-size: clamp(2.5rem, 5vw, 4.5rem);
  line-height: 1;
  margin: 10px 0 14px;
  letter-spacing: -0.04em;
  background: linear-gradient(135deg, #312e81 0%, #6366f1 38%, #0f766e 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.hero-copy,
.hero-panel {
  border-radius: var(--radius-xl);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  backdrop-filter: blur(18px);
  box-shadow: var(--shadow-md);
}

.hero-copy {
  padding: 40px;
}

.hero-panel {
  padding: 28px;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 20px;
}

.eyebrow,
.hero-panel-label,
.section-kicker {
  display: inline-flex;
  align-items: center;
  width: fit-content;
  border-radius: 999px;
  padding: 7px 12px;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.eyebrow {
  background: rgba(99, 102, 241, 0.1);
  color: var(--color-primary-strong);
}

.hero-description,
.hero-panel-copy p,
.section-description,
.insight-hint,
.empty-state p {
  color: var(--color-muted);
  margin: 0;
}

.hero-description {
  max-width: 720px;
  font-size: 1.05rem;
}

.hero-panel-label {
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
  margin-bottom: 12px;
}

.create-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  min-height: 54px;
  padding: 0 22px;
  border: none;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--color-primary), var(--color-primary-strong));
  color: #ffffff;
  font-size: 1rem;
  font-weight: 700;
  box-shadow: 0 18px 30px rgba(79, 70, 229, 0.26);
  transition: transform 0.2s ease, box-shadow 0.2s ease, filter 0.2s ease;
}

.create-btn:hover {
  transform: translateY(-1px);
  filter: brightness(1.02);
  box-shadow: 0 22px 34px rgba(79, 70, 229, 0.3);
}

.plus-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.2);
  font-size: 1.2rem;
}

.insight-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.insight-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 24px;
  border-radius: var(--radius-lg);
  background: rgba(255, 255, 255, 0.76);
  border: 1px solid var(--color-border);
  box-shadow: var(--shadow-sm);
  backdrop-filter: blur(18px);
}

.insight-label {
  font-size: 0.85rem;
  color: var(--color-muted);
}

.insight-value {
  font-size: 2rem;
  line-height: 1;
}

.dashboard-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 24px;
}

.task-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
  padding: 28px;
  border-radius: var(--radius-xl);
  border: 1px solid var(--color-border);
  background: var(--color-surface);
  box-shadow: var(--shadow-md);
  backdrop-filter: blur(18px);
}

.section-heading {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  align-items: flex-start;
}

.section-kicker {
  background: rgba(99, 102, 241, 0.1);
  color: var(--color-primary-strong);
  margin-bottom: 12px;
}

.section-kicker-progress {
  background: rgba(16, 185, 129, 0.12);
  color: #047857;
}

.section-title {
  font-size: 1.7rem;
  margin: 0 0 10px;
  line-height: 1.1;
}

.section-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 40px;
  height: 40px;
  padding: 0 12px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.06);
  color: var(--color-text);
  font-weight: 700;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.empty-state {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
  width: 100%;
  min-height: 220px;
  padding: 28px;
  border-radius: var(--radius-lg);
  border: 1px dashed rgba(148, 163, 184, 0.55);
  background: rgba(248, 250, 252, 0.9);
  text-align: left;
}

.empty-state strong {
  font-size: 1.05rem;
}

.empty-icon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 38px;
  height: 38px;
  border-radius: 12px;
  background: rgba(99, 102, 241, 0.1);
  color: var(--color-primary-strong);
  font-weight: 700;
}

@media (max-width: 1080px) {
  .hero-section,
  .dashboard-grid,
  .insight-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 767px) {
  .app-shell {
    padding: 18px 14px 36px;
  }

  .hero-copy,
  .hero-panel,
  .task-section,
  .insight-card,
  .error-state {
    padding: 22px;
  }

  .section-heading {
    flex-direction: column;
    align-items: stretch;
  }

  .section-count {
    align-self: flex-start;
  }
}
</style>
