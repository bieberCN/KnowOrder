<template>
  <div class="campus-home" :class="`portal-${campus.portal}`">
    <!-- 欢迎横幅 -->
    <div class="welcome-banner">
      <div class="welcome-content">
        <h1 class="welcome-title">{{ welcomeMessage }}</h1>
        <p class="welcome-subtitle">{{ welcomeSubtitle }}</p>
      </div>
      <div class="welcome-stats">
        <div class="stat-item" v-for="stat in portalStats" :key="stat.label">
          <div class="stat-value">{{ stat.value }}</div>
          <div class="stat-label">{{ stat.label }}</div>
        </div>
      </div>
    </div>

    <!-- 学生端首页 -->
    <div v-if="campus.portal === 'student'" class="student-dashboard">
      <!-- 学习进度 -->
      <section class="dashboard-section">
        <h2 class="section-title">学习进度</h2>
        <div class="progress-overview">
          <div class="progress-card">
            <div class="progress-header">
              <span>本学期总进度</span>
              <strong>{{ studentProgress }}%</strong>
            </div>
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: studentProgress + '%' }"></div>
            </div>
            <p class="progress-hint">已完成 {{ completedCourses }} / {{ totalCourses }} 门课程</p>
          </div>
        </div>
      </section>

      <!-- 我的课程 -->
      <section class="dashboard-section">
        <div class="section-header">
          <h2 class="section-title">我的课程</h2>
          <router-link to="/campus/courses" class="view-all">
            查看全部 →
          </router-link>
        </div>
        <div class="courses-grid">
          <div v-for="course in studentCourses" :key="course.id" class="course-card">
            <div class="course-cover" :style="{ background: getCourseGradient(course.id) }">
              <span class="course-code">{{ course.code }}</span>
            </div>
            <div class="course-info">
              <h3 class="course-title">{{ course.name }}</h3>
              <p class="course-teacher">{{ course.teacher }}</p>
              <div class="course-progress">
                <div class="course-progress-bar">
                  <div class="course-progress-fill" :style="{ width: course.progress + '%' }"></div>
                </div>
                <span class="course-progress-text">{{ course.progress }}%</span>
              </div>
            </div>
            <div class="course-actions">
              <button @click="enterCourse(course)" class="btn-enter">进入课程</button>
            </div>
          </div>
        </div>
      </section>

      <!-- 待办事项 -->
      <section class="dashboard-section">
        <h2 class="section-title">待办事项</h2>
        <div class="todo-list">
          <div v-for="todo in studentTodos" :key="todo.id" class="todo-item">
            <div class="todo-icon" :class="todo.type">
              <span v-if="todo.type === 'exam'">📝</span>
              <span v-if="todo.type === 'homework'">📚</span>
              <span v-if="todo.type === 'quiz'">✍️</span>
            </div>
            <div class="todo-content">
              <h4>{{ todo.title }}</h4>
              <p>{{ todo.course }} • 截止时间：{{ todo.deadline }}</p>
            </div>
            <button class="todo-btn">开始</button>
          </div>
          <div v-if="!studentTodos.length" class="empty-state">
            <p>🎉 暂无待办事项</p>
          </div>
        </div>
      </section>
    </div>

    <!-- 教师端首页 -->
    <div v-if="campus.portal === 'teacher'" class="teacher-dashboard">
      <!-- 统计卡片 -->
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-icon" style="background: #1890ff15; color: #1890ff">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>
            </svg>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ teacherCourses.length }}</div>
            <div class="stat-label">授课课程</div>
          </div>
        </div>

        <div class="stat-card">
          <div class="stat-icon" style="background: #52c41a15; color: #52c41a">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/>
            </svg>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ totalStudents }}</div>
            <div class="stat-label">学生总数</div>
          </div>
        </div>

        <div class="stat-card">
          <div class="stat-icon" style="background: #faad1415; color: #faad14">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/>
            </svg>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ pendingGrading }}</div>
            <div class="stat-label">待批改</div>
          </div>
        </div>

        <div class="stat-card">
          <div class="stat-icon" style="background: #722ed115; color: #722ed1">
            <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
            </svg>
          </div>
          <div class="stat-info">
            <div class="stat-number">{{ avgScore }}%</div>
            <div class="stat-label">平均成绩</div>
          </div>
        </div>
      </div>

      <!-- 我的课程 -->
      <section class="dashboard-section">
        <div class="section-header">
          <h2 class="section-title">我的课程</h2>
          <button class="btn-primary">+ 创建课程</button>
        </div>
        <div class="courses-grid">
          <div v-for="course in teacherCourses" :key="course.id" class="course-card teacher">
            <div class="course-cover" :style="{ background: getCourseGradient(course.id) }">
              <span class="course-badge">{{ course.students }}人</span>
            </div>
            <div class="course-info">
              <h3 class="course-title">{{ course.name }}</h3>
              <p class="course-meta">{{ course.class }} • {{ course.semester }}</p>
              <div class="course-stats">
                <span>进度：第{{ course.chapter }}章</span>
              </div>
            </div>
            <div class="course-actions">
              <button @click="enterCourse(course)" class="btn-enter">进入课程</button>
            </div>
          </div>
        </div>
      </section>

      <!-- 待处理任务 -->
      <section class="dashboard-section">
        <h2 class="section-title">待处理</h2>
        <div class="tasks-list">
          <div v-for="task in teacherTasks" :key="task.id" class="task-item">
            <div class="task-icon">{{ task.icon }}</div>
            <div class="task-content">
              <h4>{{ task.title }}</h4>
              <p>{{ task.description }}</p>
            </div>
            <button class="task-btn">处理</button>
          </div>
        </div>
      </section>
    </div>

    <!-- 教务端首页 -->
    <div v-if="campus.portal === 'academic'" class="academic-dashboard">
      <!-- 系统概览 -->
      <div class="stats-grid large">
        <div class="stat-card featured">
          <div class="stat-header">
            <h3>系统概览</h3>
            <span class="stat-badge">本学期</span>
          </div>
          <div class="stat-grid">
            <div class="stat-item">
              <div class="stat-number">{{ academicStats.courses }}</div>
              <div class="stat-label">开设课程</div>
            </div>
            <div class="stat-item">
              <div class="stat-number">{{ academicStats.teachers }}</div>
              <div class="stat-label">任课教师</div>
            </div>
            <div class="stat-item">
              <div class="stat-number">{{ academicStats.students }}</div>
              <div class="stat-label">在校学生</div>
            </div>
            <div class="stat-item">
              <div class="stat-number">{{ academicStats.classes }}</div>
              <div class="stat-label">教学班级</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 审批队列 -->
      <section class="dashboard-section">
        <h2 class="section-title">待审批</h2>
        <div class="approval-list">
          <div v-for="item in approvalQueue" :key="item.id" class="approval-item">
            <div class="approval-icon">🔔</div>
            <div class="approval-content">
              <h4>{{ item.title }}</h4>
              <p>{{ item.submitter }} • {{ item.time }}</p>
            </div>
            <div class="approval-actions">
              <button class="btn-approve">通过</button>
              <button class="btn-reject">拒绝</button>
            </div>
          </div>
          <div v-if="!approvalQueue.length" class="empty-state">
            <p>✅ 暂无待审批事项</p>
          </div>
        </div>
      </section>

      <!-- 数据报表 -->
      <section class="dashboard-section">
        <h2 class="section-title">数据报表</h2>
        <div class="charts-grid">
          <div class="chart-card">
            <h3>课程开设趋势</h3>
            <div class="chart-placeholder">
              [图表区域 - 将集成 ECharts]
            </div>
          </div>
          <div class="chart-card">
            <h3>学生选课分布</h3>
            <div class="chart-placeholder">
              [图表区域 - 将集成 ECharts]
            </div>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { campusAPI } from '@/api/campus'

const router = useRouter()
const campus = useCampusStore()

// 欢迎信息
const welcomeMessage = computed(() => {
  const hour = new Date().getHours()
  const greeting = hour < 12 ? '早上好' : hour < 18 ? '下午好' : '晚上好'
  return `${greeting}，${campus.user?.name || '同学'}！`
})

const welcomeSubtitle = computed(() => {
  if (campus.portal === 'student') return '继续你的学习旅程'
  if (campus.portal === 'teacher') return '今天有 ' + pendingGrading.value + ' 份作业待批改'
  return '系统运行正常'
})

// 统计数据
const portalStats = computed(() => {
  if (campus.portal === 'student') {
    return [
      { label: '在读课程', value: totalCourses.value },
      { label: '已完成', value: completedCourses.value },
      { label: '待办事项', value: studentTodos.value.length }
    ]
  } else if (campus.portal === 'teacher') {
    return [
      { label: '授课课程', value: teacherCourses.value.length },
      { label: '学生总数', value: totalStudents.value },
      { label: '待批改', value: pendingGrading.value }
    ]
  } else {
    return [
      { label: '开设课程', value: academicStats.value.courses },
      { label: '任课教师', value: academicStats.value.teachers },
      { label: '在校学生', value: academicStats.value.students }
    ]
  }
})

// 学生端数据
const studentCourses = ref([
  { id: '1', name: 'C语言程序设计', code: 'CS101', teacher: '王老师', progress: 70 },
  { id: '2', name: '数据结构', code: 'CS102', teacher: '李老师', progress: 45 },
  { id: '3', name: '算法设计', code: 'CS201', teacher: '张老师', progress: 30 }
])

const studentTodos = ref([
  { id: '1', type: 'homework', title: '数据结构作业 1', course: '数据结构', deadline: '12月15日' },
  { id: '2', type: 'exam', title: '算法设计期中考试', course: '算法设计', deadline: '12月20日' }
])

const totalCourses = computed(() => studentCourses.value.length)
const completedCourses = computed(() => studentCourses.value.filter(c => c.progress === 100).length)
const studentProgress = computed(() => {
  const total = studentCourses.value.reduce((sum, c) => sum + c.progress, 0)
  return Math.round(total / studentCourses.value.length)
})

// 教师端数据
const teacherCourses = ref([
  { id: '1', name: 'C语言程序设计', class: '2601班', semester: '2026-2027第一学期', students: 45, chapter: 5 },
  { id: '2', name: '数据结构', class: '2602班', semester: '2026-2027第一学期', students: 38, chapter: 3 }
])

const teacherTasks = ref([
  { id: '1', icon: '📝', title: '考试阅卷', description: '数据结构期中考试（12份待批改）' },
  { id: '2', icon: '👥', title: '成员审核', description: 'C语言课程（3人待审核）' }
])

const totalStudents = computed(() => teacherCourses.value.reduce((sum, c) => sum + c.students, 0))
const pendingGrading = ref(12)
const avgScore = ref(85)

// 教务端数据
const academicStats = ref({
  courses: 48,
  teachers: 15,
  students: 320,
  classes: 12
})

const approvalQueue = ref([
  { id: '1', title: '王老师申请开设"Python程序设计"课程', submitter: '王老师', time: '1小时前' },
  { id: '2', title: '李老师申请修改"数据结构"课程大纲', submitter: '李老师', time: '3小时前' }
])

// 方法
const getCourseGradient = (id: string) => {
  const gradients = [
    'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
    'linear-gradient(135deg, #f093fb 0%, #f5576c 100%)',
    'linear-gradient(135deg, #4facfe 0%, #00f2fe 100%)',
    'linear-gradient(135deg, #43e97b 0%, #38f9d7 100%)',
    'linear-gradient(135deg, #fa709a 0%, #fee140 100%)'
  ]
  const index = parseInt(id) % gradients.length
  return gradients[index]
}

const enterCourse = (course: any) => {
  router.push(`/campus/course/${course.id}`)
}

// 初始化
onMounted(async () => {
  // 加载数据
  try {
    // const data = await campusAPI.getDashboard()
    // 更新数据...
  } catch (error) {
    console.error('加载数据失败:', error)
  }
})
</script>

<style scoped>
/* ==================== 基础样式 ==================== */
.campus-home {
  max-width: 1400px;
  margin: 0 auto;
}

/* ==================== 欢迎横幅 ==================== */
.welcome-banner {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 16px;
  padding: 2rem;
  color: white;
  margin-bottom: 2rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
  box-shadow: 0 4px 20px rgba(102, 126, 234, 0.3);
}

.welcome-title {
  font-size: 28px;
  font-weight: 600;
  margin: 0 0 0.5rem 0;
}

.welcome-subtitle {
  font-size: 16px;
  opacity: 0.9;
  margin: 0;
}

.welcome-stats {
  display: flex;
  gap: 3rem;
}

.stat-item {
  text-align: center;
}

.stat-value {
  font-size: 32px;
  font-weight: 700;
  margin-bottom: 0.25rem;
}

.stat-label {
  font-size: 14px;
  opacity: 0.9;
}

/* ==================== 区块 ==================== */
.dashboard-section {
  margin-bottom: 2rem;
}

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
}

.section-title {
  font-size: 20px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 1rem 0;
}

.view-all {
  color: #667eea;
  text-decoration: none;
  font-size: 14px;
  font-weight: 500;
}

.view-all:hover {
  text-decoration: underline;
}

/* ==================== 进度卡片 ==================== */
.progress-overview {
  margin-bottom: 2rem;
}

.progress-card {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.progress-header strong {
  font-size: 24px;
  color: #667eea;
}

.progress-bar {
  height: 12px;
  background: #f5f7fa;
  border-radius: 6px;
  overflow: hidden;
  margin-bottom: 0.5rem;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
  transition: width 0.3s ease;
}

.progress-hint {
  font-size: 14px;
  color: #666;
  margin: 0;
}

/* ==================== 课程网格 ==================== */
.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

.course-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
}

.course-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.course-cover {
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: 600;
  font-size: 24px;
  position: relative;
}

.course-code {
  font-size: 20px;
  font-weight: 600;
}

.course-badge {
  position: absolute;
  top: 1rem;
  right: 1rem;
  background: rgba(255, 255, 255, 0.3);
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 12px;
}

.course-info {
  padding: 1.25rem;
}

.course-title {
  font-size: 16px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 0.5rem 0;
}

.course-teacher,
.course-meta {
  font-size: 14px;
  color: #666;
  margin: 0 0 1rem 0;
}

.course-progress {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.course-progress-bar {
  flex: 1;
  height: 6px;
  background: #f5f7fa;
  border-radius: 3px;
  overflow: hidden;
}

.course-progress-fill {
  height: 100%;
  background: #667eea;
  transition: width 0.3s ease;
}

.course-progress-text {
  font-size: 13px;
  color: #667eea;
  font-weight: 500;
}

.course-stats {
  font-size: 13px;
  color: #666;
}

.course-actions {
  padding: 0 1.25rem 1.25rem;
}

.btn-enter {
  width: 100%;
  padding: 0.75rem;
  border-radius: 8px;
  border: none;
  background: #f5f7fa;
  color: #1a1a1a;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-enter:hover {
  background: #667eea;
  color: white;
}

/* ==================== 统计卡片网格 ==================== */
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.stat-card {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  display: flex;
  align-items: center;
  gap: 1rem;
}

.stat-icon {
  width: 56px;
  height: 56px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.stat-info {
  flex: 1;
}

.stat-number {
  font-size: 28px;
  font-weight: 700;
  color: #1a1a1a;
  margin-bottom: 0.25rem;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

/* ==================== 待办/任务列表 ==================== */
.todo-list,
.tasks-list,
.approval-list {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.todo-item,
.task-item,
.approval-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1rem;
  border-radius: 8px;
  transition: background 0.2s;
}

.todo-item:hover,
.task-item:hover,
.approval-item:hover {
  background: #f5f7fa;
}

.todo-icon,
.task-icon,
.approval-icon {
  font-size: 24px;
}

.todo-content,
.task-content,
.approval-content {
  flex: 1;
}

.todo-content h4,
.task-content h4,
.approval-content h4 {
  font-size: 15px;
  font-weight: 500;
  color: #1a1a1a;
  margin: 0 0 0.25rem 0;
}

.todo-content p,
.task-content p,
.approval-content p {
  font-size: 13px;
  color: #666;
  margin: 0;
}

.todo-btn,
.task-btn {
  padding: 0.5rem 1.5rem;
  border-radius: 6px;
  border: 1px solid #e0e0e0;
  background: white;
  color: #667eea;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.todo-btn:hover,
.task-btn:hover {
  background: #667eea;
  color: white;
  border-color: #667eea;
}

.approval-actions {
  display: flex;
  gap: 0.5rem;
}

.btn-approve,
.btn-reject {
  padding: 0.5rem 1rem;
  border-radius: 6px;
  border: none;
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-approve {
  background: #52c41a;
  color: white;
}

.btn-reject {
  background: #f5f7fa;
  color: #666;
}

/* ==================== 空状态 ==================== */
.empty-state {
  text-align: center;
  padding: 3rem 1rem;
  color: #999;
}

.empty-state p {
  font-size: 15px;
  margin: 0;
}

/* ==================== 图表 ==================== */
.charts-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(400px, 1fr));
  gap: 1.5rem;
}

.chart-card {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.chart-card h3 {
  font-size: 16px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 1rem 0;
}

.chart-placeholder {
  height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f5f7fa;
  border-radius: 8px;
  color: #999;
  font-size: 14px;
}

/* ==================== 按钮 ==================== */
.btn-primary {
  padding: 0.75rem 1.5rem;
  border-radius: 8px;
  border: none;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  box-shadow: 0 2px 8px rgba(102, 126, 234, 0.3);
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.4);
}

/* ==================== 三端主题 ==================== */
.portal-student .welcome-banner {
  background: linear-gradient(135deg, #1890ff 0%, #096dd9 100%);
}

.portal-teacher .welcome-banner {
  background: linear-gradient(135deg, #52c41a 0%, #389e0d 100%);
}

.portal-academic .welcome-banner {
  background: linear-gradient(135deg, #722ed1 0%, #531dab 100%);
}

/* ==================== 响应式 ==================== */
@media (max-width: 768px) {
  .welcome-banner {
    flex-direction: column;
    align-items: flex-start;
    gap: 1.5rem;
  }

  .welcome-stats {
    width: 100%;
    justify-content: space-between;
  }

  .courses-grid {
    grid-template-columns: 1fr;
  }

  .charts-grid {
    grid-template-columns: 1fr;
  }
}
</style>
