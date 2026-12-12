<template>
  <div class="campus-home-professional" :class="`portal-${campus.portal}`">
    <!-- 欢迎区 -->
    <section class="welcome-section">
      <div class="welcome-content">
        <h1 class="welcome-title">{{ welcomeMessage }}</h1>
        <p class="welcome-subtitle">{{ welcomeSubtitle }}</p>
      </div>
      <div class="quick-stats">
        <div class="quick-stat-item" v-for="stat in quickStats" :key="stat.label">
          <div class="stat-value">{{ stat.value }}</div>
          <div class="stat-label">{{ stat.label }}</div>
        </div>
      </div>
    </section>

    <!-- 学生端首页 -->
    <div v-if="campus.portal === 'student'" class="student-view">
      <!-- 学习进度 -->
      <section class="content-section">
        <h2 class="section-title">学习进度概览</h2>
        <div class="progress-cards">
          <div class="progress-card-pro">
            <div class="progress-header">
              <div class="progress-info">
                <h3>本学期总进度</h3>
                <p class="progress-desc">已完成 {{ completedCourses }} / {{ totalCourses }} 门课程</p>
              </div>
              <div class="progress-percentage">{{ studentProgress }}%</div>
            </div>
            <div class="progress-bar-pro">
              <div class="progress-fill-pro" :style="{ width: studentProgress + '%' }"></div>
            </div>
          </div>
        </div>
      </section>

      <!-- 我的课程 -->
      <section class="content-section">
        <div class="section-header">
          <h2 class="section-title">我的课程</h2>
          <router-link to="/campus/courses" class="view-all-link">
            查看全部
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="5" y1="12" x2="19" y2="12"/>
              <polyline points="12 5 19 12 12 19"/>
            </svg>
          </router-link>
        </div>
        <div class="courses-grid-pro">
          <div
            v-for="course in studentCourses"
            :key="course.id"
            class="course-card-pro"
            @click="enterCourse(course)"
          >
            <div class="course-cover-pro" :style="{ background: getCourseGradient(course.id) }">
              <span class="course-code">{{ course.code }}</span>
            </div>
            <div class="course-body">
              <h3 class="course-title-pro">{{ course.name }}</h3>
              <p class="course-teacher">{{ course.teacher }}</p>
              <div class="course-meta">
                <span class="meta-item">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <circle cx="12" cy="12" r="10"/>
                    <polyline points="12 6 12 12 16 14"/>
                  </svg>
                  {{ course.hours }} 课时
                </span>
                <span class="meta-item">
                  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/>
                    <circle cx="9" cy="7" r="4"/>
                  </svg>
                  {{ course.students }} 人
                </span>
              </div>
              <div class="course-progress-pro">
                <div class="course-progress-track">
                  <div class="course-progress-bar" :style="{ width: course.progress + '%' }"></div>
                </div>
                <span class="course-progress-text">{{ course.progress }}%</span>
              </div>
            </div>
          </div>
        </div>
      </section>

      <!-- 待办事项 -->
      <section class="content-section">
        <h2 class="section-title">待办事项</h2>
        <div class="todo-cards">
          <div v-for="todo in studentTodos" :key="todo.id" class="todo-card-pro">
            <div class="todo-icon-pro" :class="todo.type">
              <svg v-if="todo.type === 'exam'" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
                <polyline points="14 2 14 8 20 8"/>
              </svg>
              <svg v-if="todo.type === 'homework'" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/>
                <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>
              </svg>
              <svg v-if="todo.type === 'quiz'" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="10"/>
                <path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/>
                <line x1="12" y1="17" x2="12.01" y2="17"/>
              </svg>
            </div>
            <div class="todo-content-pro">
              <h4 class="todo-title">{{ todo.title }}</h4>
              <p class="todo-meta">{{ todo.course }} · 截止时间：{{ todo.deadline }}</p>
            </div>
            <button class="todo-action-btn">开始</button>
          </div>
          <div v-if="!studentTodos.length" class="empty-state-pro">
            <div class="empty-icon">🎉</div>
            <h3 class="empty-title">暂无待办事项</h3>
            <p class="empty-desc">您已完成所有任务，休息一下吧！</p>
          </div>
        </div>
      </section>
    </div>

    <!-- 教师端首页 -->
    <div v-if="campus.portal === 'teacher'" class="teacher-view">
      <!-- 统计卡片 -->
      <div class="stats-grid-pro">
        <div class="stat-card-pro">
          <div class="stat-icon-wrapper" style="background: #eff6ff; color: #2563eb">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/>
              <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>
            </svg>
          </div>
          <div class="stat-data">
            <div class="stat-number">{{ teacherCourses.length }}</div>
            <div class="stat-label">授课课程</div>
          </div>
        </div>

        <div class="stat-card-pro">
          <div class="stat-icon-wrapper" style="background: #f0fdf4; color: #10b981">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/>
              <circle cx="9" cy="7" r="4"/>
            </svg>
          </div>
          <div class="stat-data">
            <div class="stat-number">{{ totalStudents }}</div>
            <div class="stat-label">学生总数</div>
          </div>
        </div>

        <div class="stat-card-pro">
          <div class="stat-icon-wrapper" style="background: #fef3c7; color: #f59e0b">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
            </svg>
          </div>
          <div class="stat-data">
            <div class="stat-number">{{ pendingGrading }}</div>
            <div class="stat-label">待批改</div>
          </div>
        </div>

        <div class="stat-card-pro">
          <div class="stat-icon-wrapper" style="background: #f5f3ff; color: #8b5cf6">
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
            </svg>
          </div>
          <div class="stat-data">
            <div class="stat-number">{{ avgScore }}%</div>
            <div class="stat-label">平均成绩</div>
          </div>
        </div>
      </div>

      <!-- 我的课程 -->
      <section class="content-section">
        <div class="section-header">
          <h2 class="section-title">我的课程</h2>
          <button class="btn-pro">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="12" y1="5" x2="12" y2="19"/>
              <line x1="5" y1="12" x2="19" y2="12"/>
            </svg>
            创建课程
          </button>
        </div>
        <div class="courses-grid-pro">
          <div
            v-for="course in teacherCourses"
            :key="course.id"
            class="course-card-pro teacher"
          >
            <div class="course-cover-pro" :style="{ background: getCourseGradient(course.id) }">
              <span class="course-code">{{ course.code }}</span>
            </div>
            <div class="course-body">
              <h3 class="course-title-pro">{{ course.name }}</h3>
              <div class="course-stats">
                <span class="stat">{{ course.students }} 名学生</span>
                <span class="stat">{{ course.assignments }} 项作业</span>
              </div>
              <div class="course-actions">
                <button class="btn-outline-sm">管理课程</button>
                <button class="btn-ghost-sm">查看统计</button>
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'

const router = useRouter()
const campus = useCampusStore()

// 欢迎消息
const welcomeMessage = computed(() => {
  const hour = new Date().getHours()
  const name = campus.user?.name || '同学'
  if (hour < 6) return `凌晨好，${name}`
  if (hour < 12) return `早上好，${name}`
  if (hour < 18) return `下午好，${name}`
  return `晚上好，${name}`
})

const welcomeSubtitle = computed(() => {
  const portal = campus.portal
  if (portal === 'student') return '开始今天的学习之旅'
  if (portal === 'teacher') return '管理您的课程和学生'
  return '管理教学事务'
})

// 快速统计
const quickStats = computed(() => {
  if (campus.portal === 'student') {
    return [
      { value: '5', label: '在修课程' },
      { value: '3', label: '待办任务' },
      { value: '82%', label: '平均进度' }
    ]
  }
  return [
    { value: '8', label: '授课课程' },
    { value: '245', label: '学生总数' },
    { value: '12', label: '待批改' }
  ]
})

// 学生数据
const studentProgress = ref(82)
const completedCourses = ref(3)
const totalCourses = ref(5)

const studentCourses = ref([
  {
    id: 1,
    code: 'CS101',
    name: '数据结构与算法',
    teacher: '张教授',
    hours: 48,
    students: 120,
    progress: 85
  },
  {
    id: 2,
    code: 'CS201',
    name: '操作系统原理',
    teacher: '李教授',
    hours: 64,
    students: 95,
    progress: 72
  },
  {
    id: 3,
    code: 'CS301',
    name: '计算机网络',
    teacher: '王教授',
    hours: 56,
    students: 110,
    progress: 90
  }
])

const studentTodos = ref([
  {
    id: 1,
    type: 'exam',
    title: '操作系统期中考试',
    course: '操作系统原理',
    deadline: '2026-12-15 14:00'
  },
  {
    id: 2,
    type: 'homework',
    title: '算法分析作业 #3',
    course: '数据结构与算法',
    deadline: '2026-12-18 23:59'
  },
  {
    id: 3,
    type: 'quiz',
    title: '网络协议小测验',
    course: '计算机网络',
    deadline: '2026-12-20 10:00'
  }
])

// 教师数据
const teacherCourses = ref([
  {
    id: 1,
    code: 'CS101',
    name: '数据结构与算法',
    students: 120,
    assignments: 8
  },
  {
    id: 2,
    code: 'CS201',
    name: '操作系统原理',
    students: 95,
    assignments: 6
  }
])

const totalStudents = ref(245)
const pendingGrading = ref(12)
const avgScore = ref(85)

// 方法
const getCourseGradient = (id: number) => {
  const gradients = [
    'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
    'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
    'linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)',
    'linear-gradient(135deg, #fa709a 0%, #fee140 100%)'
  ]
  return gradients[id % gradients.length]
}

const enterCourse = (course: any) => {
  router.push(`/campus/courses/${course.id}`)
}
</script>

<style scoped>
.campus-home-professional {
  max-width: 1600px;
  margin: 0 auto;
}

/* ========== 欢迎区 ========== */
.welcome-section {
  background: linear-gradient(135deg, #ffffff 0%, #f8fafc 100%);
  border-radius: 24px;
  padding: 48px;
  margin-bottom: 48px;
  border: 1px solid #e2e8f0;
}

.welcome-content {
  margin-bottom: 32px;
}

.welcome-title {
  font-size: 48px;
  font-weight: 700;
  color: #0f172a;
  margin: 0 0 12px 0;
  line-height: 1.2;
  letter-spacing: -0.02em;
}

.welcome-subtitle {
  font-size: 20px;
  color: #64748b;
  margin: 0;
}

.quick-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 32px;
}

.quick-stat-item {
  text-align: center;
  padding: 24px;
  background: rgba(255, 255, 255, 0.6);
  border-radius: 16px;
  border: 1px solid rgba(226, 232, 240, 0.6);
}

.stat-value {
  font-size: 36px;
  font-weight: 700;
  color: #2563eb;
  margin-bottom: 8px;
}

.stat-label {
  font-size: 15px;
  color: #64748b;
}

/* ========== 内容区块 ========== */
.content-section {
  margin-bottom: 48px;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
}

.section-title {
  font-size: 30px;
  font-weight: 700;
  color: #0f172a;
  margin: 0;
  letter-spacing: -0.01em;
}

.view-all-link {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
  color: #2563eb;
  text-decoration: none;
  transition: all 0.2s;
}

.view-all-link:hover {
  gap: 12px;
  color: #1e40af;
}

/* ========== 进度卡片 ========== */
.progress-cards {
  display: grid;
  gap: 24px;
}

.progress-card-pro {
  background: #ffffff;
  border-radius: 20px;
  padding: 36px;
  border: 1px solid #e2e8f0;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.04);
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}

.progress-info h3 {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 8px 0;
}

.progress-desc {
  font-size: 15px;
  color: #64748b;
  margin: 0;
}

.progress-percentage {
  font-size: 48px;
  font-weight: 700;
  color: #2563eb;
  line-height: 1;
}

.progress-bar-pro {
  height: 16px;
  background: #f1f5f9;
  border-radius: 999px;
  overflow: hidden;
}

.progress-fill-pro {
  height: 100%;
  background: linear-gradient(90deg, #3b82f6 0%, #2563eb 100%);
  border-radius: 999px;
  transition: width 0.6s ease;
}

/* ========== 统计卡片网格 ========== */
.stats-grid-pro {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 24px;
  margin-bottom: 48px;
}

.stat-card-pro {
  background: #ffffff;
  border-radius: 20px;
  padding: 32px;
  border: 1px solid #e2e8f0;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;
  gap: 24px;
  transition: all 0.3s;
}

.stat-card-pro:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.08);
}

.stat-icon-wrapper {
  width: 72px;
  height: 72px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.stat-data {
  flex: 1;
}

.stat-number {
  font-size: 36px;
  font-weight: 700;
  color: #0f172a;
  margin-bottom: 4px;
  line-height: 1;
}

.stat-label {
  font-size: 15px;
  color: #64748b;
}

/* ========== 课程网格 ========== */
.courses-grid-pro {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 24px;
}

.course-card-pro {
  background: #ffffff;
  border-radius: 20px;
  overflow: hidden;
  border: 1px solid #e2e8f0;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.04);
  transition: all 0.3s;
  cursor: pointer;
}

.course-card-pro:hover {
  transform: translateY(-6px);
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.1);
  border-color: #cbd5e1;
}

.course-cover-pro {
  height: 160px;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.course-code {
  font-size: 24px;
  font-weight: 700;
  color: #ffffff;
  text-shadow: 0 2px 8px rgba(0, 0, 0, 0.2);
}

.course-body {
  padding: 28px;
}

.course-title-pro {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 8px 0;
  line-height: 1.4;
}

.course-teacher {
  font-size: 15px;
  color: #64748b;
  margin: 0 0 20px 0;
}

.course-meta {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  color: #64748b;
}

.meta-item svg {
  flex-shrink: 0;
}

.course-progress-pro {
  display: flex;
  align-items: center;
  gap: 12px;
}

.course-progress-track {
  flex: 1;
  height: 8px;
  background: #f1f5f9;
  border-radius: 999px;
  overflow: hidden;
}

.course-progress-bar {
  height: 100%;
  background: linear-gradient(90deg, #3b82f6 0%, #2563eb 100%);
  border-radius: 999px;
  transition: width 0.6s ease;
}

.course-progress-text {
  font-size: 14px;
  font-weight: 600;
  color: #2563eb;
  min-width: 45px;
  text-align: right;
}

.course-stats {
  display: flex;
  gap: 16px;
  margin-bottom: 20px;
}

.stat {
  font-size: 14px;
  color: #64748b;
}

.course-actions {
  display: flex;
  gap: 12px;
}

/* ========== 待办卡片 ========== */
.todo-cards {
  display: grid;
  gap: 16px;
}

.todo-card-pro {
  background: #ffffff;
  border-radius: 16px;
  padding: 24px;
  border: 1px solid #e2e8f0;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.04);
  display: flex;
  align-items: center;
  gap: 20px;
  transition: all 0.2s;
}

.todo-card-pro:hover {
  border-color: #cbd5e1;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.08);
}

.todo-icon-pro {
  width: 56px;
  height: 56px;
  border-radius: 14px;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.todo-icon-pro.exam {
  background: #fef3c7;
  color: #f59e0b;
}

.todo-icon-pro.homework {
  background: #dbeafe;
  color: #2563eb;
}

.todo-icon-pro.quiz {
  background: #dcfce7;
  color: #10b981;
}

.todo-content-pro {
  flex: 1;
  min-width: 0;
}

.todo-title {
  font-size: 17px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 6px 0;
}

.todo-meta {
  font-size: 14px;
  color: #64748b;
  margin: 0;
}

.todo-action-btn {
  padding: 10px 24px;
  font-size: 15px;
  font-weight: 600;
  color: #2563eb;
  background: #eff6ff;
  border: 1px solid #bfdbfe;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
  flex-shrink: 0;
}

.todo-action-btn:hover {
  background: #dbeafe;
  border-color: #93c5fd;
}

/* ========== 按钮 ========== */
.btn-pro {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 12px 24px;
  font-size: 15px;
  font-weight: 600;
  color: #ffffff;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  border: none;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.2s;
  box-shadow: 0 2px 8px rgba(37, 99, 235, 0.3);
}

.btn-pro:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(37, 99, 235, 0.4);
}

.btn-outline-sm {
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 500;
  color: #2563eb;
  background: transparent;
  border: 1px solid #cbd5e1;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-outline-sm:hover {
  background: #eff6ff;
  border-color: #3b82f6;
}

.btn-ghost-sm {
  padding: 8px 16px;
  font-size: 14px;
  font-weight: 500;
  color: #64748b;
  background: transparent;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-ghost-sm:hover {
  background: #f1f5f9;
  color: #0f172a;
}

/* ========== 空状态 ========== */
.empty-state-pro {
  text-align: center;
  padding: 64px 32px;
  background: #ffffff;
  border-radius: 16px;
  border: 1px dashed #cbd5e1;
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 16px;
}

.empty-title {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 8px 0;
}

.empty-desc {
  font-size: 15px;
  color: #64748b;
  margin: 0;
}

/* ========== 响应式 ========== */
@media (max-width: 1280px) {
  .courses-grid-pro {
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  }
}

@media (max-width: 768px) {
  .welcome-section {
    padding: 32px;
  }

  .welcome-title {
    font-size: 36px;
  }

  .section-title {
    font-size: 24px;
  }

  .courses-grid-pro {
    grid-template-columns: 1fr;
  }

  .stats-grid-pro {
    grid-template-columns: 1fr;
  }
}
</style>
