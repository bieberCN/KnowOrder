<template>
  <div class="course-detail">
    <!-- 课程头部横幅 -->
    <div class="course-banner" :style="{ background: getCourseGradient() }">
      <div class="banner-content">
        <div class="breadcrumb">
          <router-link to="/campus/courses" class="breadcrumb-link">
            ← 返回课程列表
          </router-link>
        </div>

        <div class="course-header">
          <div class="course-info">
            <div class="course-code-badge">{{ course.code }}</div>
            <h1 class="course-name">{{ course.name }}</h1>
            <div class="course-meta">
              <span class="meta-item">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/>
                </svg>
                {{ course.teacher || course.class }}
              </span>
              <span class="meta-item">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/>
                  <line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/>
                </svg>
                {{ course.semester }}
              </span>
              <span class="meta-item" v-if="course.students">
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/>
                  <path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/>
                </svg>
                {{ course.students }} 人
              </span>
            </div>
          </div>

          <div class="course-actions" v-if="canManage">
            <button @click="showSettings = true" class="btn-white">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="3"/><path d="M12 1v6m0 6v6M5.64 5.64l4.24 4.24m4.24 4.24l4.24 4.24"/>
              </svg>
              课程设置
            </button>
          </div>
        </div>

        <!-- 进度条（学生端） -->
        <div v-if="isStudent && course.progress !== undefined" class="banner-progress">
          <div class="progress-info">
            <span>学习进度</span>
            <strong>{{ course.progress }}%</strong>
          </div>
          <div class="progress-bar">
            <div class="progress-fill" :style="{ width: course.progress + '%' }"></div>
          </div>
        </div>
      </div>
    </div>

    <!-- 标签页导航 -->
    <div class="tabs-nav">
      <div class="tabs-container">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          @click="activeTab = tab.key"
          :class="{ active: activeTab === tab.key }"
          class="tab-button"
        >
          <span v-html="tab.icon"></span>
          <span>{{ tab.label }}</span>
          <span v-if="tab.badge" class="tab-badge">{{ tab.badge }}</span>
        </button>
      </div>
    </div>

    <!-- 标签页内容 -->
    <div class="tab-content">
      <!-- 课程内容 -->
      <div v-if="activeTab === 'content'" class="content-tab">
        <div class="chapters-list">
          <div
            v-for="(chapter, index) in chapters"
            :key="chapter.id"
            class="chapter-card"
          >
            <div class="chapter-header" @click="toggleChapter(chapter.id)">
              <div class="chapter-info">
                <div class="chapter-number">第 {{ index + 1 }} 章</div>
                <h3 class="chapter-title">{{ chapter.title }}</h3>
                <div class="chapter-meta">
                  {{ chapter.lessons?.length || 0 }} 节课 • {{ chapter.duration || '45' }} 分钟
                </div>
              </div>
              <div class="chapter-status">
                <div v-if="chapter.completed" class="status-badge completed">
                  ✓ 已完成
                </div>
                <div v-else class="status-badge progress">
                  {{ chapter.progress || 0 }}%
                </div>
                <svg
                  width="20"
                  height="20"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2"
                  :class="{ rotated: expandedChapters.includes(chapter.id) }"
                  class="expand-icon"
                >
                  <polyline points="6 9 12 15 18 9"/>
                </svg>
              </div>
            </div>

            <!-- 课时列表 -->
            <transition name="expand">
              <div v-if="expandedChapters.includes(chapter.id)" class="lessons-list">
                <div
                  v-for="lesson in chapter.lessons"
                  :key="lesson.id"
                  class="lesson-item"
                  @click="openLesson(lesson)"
                >
                  <div class="lesson-icon">
                    <svg v-if="lesson.type === 'video'" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <polygon points="5 3 19 12 5 21 5 3"/>
                    </svg>
                    <svg v-else-if="lesson.type === 'doc'" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/>
                    </svg>
                    <svg v-else width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <circle cx="12" cy="12" r="10"/><polyline points="12 6 12 12 16 14"/>
                    </svg>
                  </div>
                  <div class="lesson-info">
                    <h4 class="lesson-title">{{ lesson.title }}</h4>
                    <div class="lesson-meta">{{ lesson.duration }} 分钟</div>
                  </div>
                  <div class="lesson-status">
                    <svg v-if="lesson.completed" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="#52c41a" stroke-width="2">
                      <polyline points="20 6 9 17 4 12"/>
                    </svg>
                    <div v-else class="play-button">播放</div>
                  </div>
                </div>
              </div>
            </transition>
          </div>

          <!-- 空状态 -->
          <div v-if="!chapters.length" class="empty-state">
            <div class="empty-icon">📚</div>
            <h3>暂无课程内容</h3>
            <p v-if="canManage">点击"添加章节"开始编辑课程内容</p>
            <button v-if="canManage" class="btn-primary">添加章节</button>
          </div>
        </div>
      </div>

      <!-- 考试 -->
      <div v-if="activeTab === 'exams'" class="exams-tab">
        <div class="exams-grid">
          <div v-for="exam in exams" :key="exam.id" class="exam-card">
            <div class="exam-header">
              <div class="exam-type" :class="exam.type">
                {{ getExamTypeText(exam.type) }}
              </div>
              <div class="exam-status" :class="exam.status">
                {{ getExamStatusText(exam.status) }}
              </div>
            </div>
            <h3 class="exam-title">{{ exam.title }}</h3>
            <div class="exam-info">
              <div class="info-item">
                <span class="label">时长：</span>
                <span class="value">{{ exam.duration }} 分钟</span>
              </div>
              <div class="info-item">
                <span class="label">题目：</span>
                <span class="value">{{ exam.questions }} 题</span>
              </div>
              <div class="info-item">
                <span class="label">开始时间：</span>
                <span class="value">{{ exam.startTime }}</span>
              </div>
              <div class="info-item" v-if="exam.score !== undefined">
                <span class="label">成绩：</span>
                <span class="value score">{{ exam.score }} 分</span>
              </div>
            </div>
            <div class="exam-actions">
              <button v-if="exam.status === 'available'" @click="startExam(exam)" class="btn-primary">
                开始考试
              </button>
              <button v-else-if="exam.status === 'in-progress'" @click="continueExam(exam)" class="btn-primary">
                继续考试
              </button>
              <button v-else-if="exam.status === 'completed'" @click="viewExamResult(exam)" class="btn-secondary">
                查看成绩
              </button>
              <button v-else class="btn-secondary" disabled>
                未开始
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- 成员 -->
      <div v-if="activeTab === 'members'" class="members-tab">
        <div class="members-header">
          <div class="search-box">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
            </svg>
            <input v-model="memberSearch" type="text" placeholder="搜索成员..." />
          </div>
          <button v-if="canManage" @click="showInviteDialog = true" class="btn-primary">
            + 邀请成员
          </button>
        </div>

        <div class="members-list">
          <div v-for="member in filteredMembers" :key="member.id" class="member-item">
            <div class="member-avatar">{{ member.name.charAt(0) }}</div>
            <div class="member-info">
              <div class="member-name">{{ member.name }}</div>
              <div class="member-email">{{ member.email }}</div>
            </div>
            <div class="member-role">{{ member.role }}</div>
            <div class="member-status">
              <div v-if="member.progress !== undefined" class="progress-mini">
                {{ member.progress }}%
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 知识库 -->
      <div v-if="activeTab === 'library'" class="library-tab">
        <div class="files-list">
          <div v-for="file in files" :key="file.id" class="file-item">
            <div class="file-icon">📄</div>
            <div class="file-info">
              <div class="file-name">{{ file.name }}</div>
              <div class="file-meta">{{ file.size }} • {{ file.uploadTime }}</div>
            </div>
            <div class="file-actions">
              <button @click="downloadFile(file)" class="btn-icon">
                <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/>
                  <line x1="12" y1="15" x2="12" y2="3"/>
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { campusAPI } from '@/api/campus'

const route = useRoute()
const router = useRouter()
const campus = useCampusStore()

// 状态
const activeTab = ref('content')
const expandedChapters = ref<string[]>([])
const memberSearch = ref('')
const showSettings = ref(false)
const showInviteDialog = ref(false)

// 课程数据
const course = ref({
  id: route.params.id,
  name: 'C语言程序设计',
  code: 'CS101',
  teacher: '王老师',
  class: '2601班',
  semester: '2026-2027 第一学期',
  students: 45,
  progress: 70
})

// 章节数据
const chapters = ref([
  {
    id: '1',
    title: 'C语言基础',
    duration: '120',
    completed: true,
    progress: 100,
    lessons: [
      { id: '1-1', title: '1.1 程序结构', type: 'video', duration: 30, completed: true },
      { id: '1-2', title: '1.2 数据类型', type: 'video', duration: 45, completed: true }
    ]
  },
  {
    id: '2',
    title: '控制结构',
    duration: '180',
    completed: false,
    progress: 50,
    lessons: [
      { id: '2-1', title: '2.1 条件语句', type: 'video', duration: 40, completed: true },
      { id: '2-2', title: '2.2 循环语句', type: 'doc', duration: 50, completed: false }
    ]
  }
])

// 考试数据
const exams = ref([
  {
    id: '1',
    title: '第一章测验',
    type: 'quiz',
    status: 'completed',
    duration: 30,
    questions: 10,
    startTime: '2026-12-01',
    score: 85
  },
  {
    id: '2',
    title: '期中考试',
    type: 'exam',
    status: 'available',
    duration: 90,
    questions: 30,
    startTime: '2026-12-20'
  }
])

// 成员数据
const members = ref([
  { id: '1', name: '张三', email: 'zhangsan@example.com', role: '学生', progress: 75 },
  { id: '2', name: '李四', email: 'lisi@example.com', role: '学生', progress: 60 }
])

// 文件数据
const files = ref([
  { id: '1', name: 'C语言教程.pdf', size: '2.5 MB', uploadTime: '2026-12-01' },
  { id: '2', name: '实验手册.docx', size: '1.2 MB', uploadTime: '2026-12-05' }
])

// 计算属性
const isStudent = computed(() => campus.portal === 'student')
const canManage = computed(() => ['teacher', 'academic'].includes(campus.portal))

const tabs = computed(() => {
  const baseTabs = [
    {
      key: 'content',
      label: '课程内容',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>'
    },
    {
      key: 'exams',
      label: '考试',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>',
      badge: exams.value.filter(e => e.status === 'available').length || undefined
    },
    {
      key: 'members',
      label: '成员',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/></svg>'
    },
    {
      key: 'library',
      label: '知识库',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M13 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><polyline points="13 2 13 9 20 9"/></svg>'
    }
  ]

  return baseTabs
})

const filteredMembers = computed(() => {
  if (!memberSearch.value) return members.value
  const q = memberSearch.value.toLowerCase()
  return members.value.filter(m =>
    m.name.toLowerCase().includes(q) ||
    m.email.toLowerCase().includes(q)
  )
})

// 方法
const getCourseGradient = () => {
  return 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)'
}

const toggleChapter = (id: string) => {
  const index = expandedChapters.value.indexOf(id)
  if (index > -1) {
    expandedChapters.value.splice(index, 1)
  } else {
    expandedChapters.value.push(id)
  }
}

const openLesson = (lesson: any) => {
  console.log('打开课时:', lesson)
  // TODO: 打开课时播放器/阅读器
}

const getExamTypeText = (type: string) => {
  const map: Record<string, string> = {
    quiz: '测验',
    exam: '考试',
    homework: '作业'
  }
  return map[type] || type
}

const getExamStatusText = (status: string) => {
  const map: Record<string, string> = {
    available: '可开始',
    'in-progress': '进行中',
    completed: '已完成',
    upcoming: '未开始'
  }
  return map[status] || status
}

const startExam = (exam: any) => {
  router.push(`/campus/exam/${exam.id}`)
}

const continueExam = (exam: any) => {
  router.push(`/campus/exam/${exam.id}`)
}

const viewExamResult = (exam: any) => {
  router.push(`/campus/exam/${exam.id}/result`)
}

const downloadFile = (file: any) => {
  console.log('下载文件:', file)
  // TODO: 实现文件下载
}

// 初始化
onMounted(async () => {
  // 加载课程详情
  try {
    // const data = await campusAPI.getCourseDetail(route.params.id as string)
    // 更新数据...
  } catch (error) {
    console.error('加载课程详情失败:', error)
  }
})
</script>

<style scoped>
/* ==================== 课程横幅 ==================== */
.course-banner {
  position: relative;
  color: white;
  overflow: hidden;
}

.banner-content {
  max-width: 1400px;
  margin: 0 auto;
  padding: 2rem;
}

.breadcrumb {
  margin-bottom: 1.5rem;
}

.breadcrumb-link {
  color: rgba(255, 255, 255, 0.9);
  text-decoration: none;
  font-size: 14px;
  transition: color 0.2s;
}

.breadcrumb-link:hover {
  color: white;
}

.course-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 2rem;
}

.course-code-badge {
  display: inline-block;
  padding: 0.25rem 0.75rem;
  background: rgba(255, 255, 255, 0.2);
  border-radius: 20px;
  font-size: 13px;
  font-weight: 500;
  margin-bottom: 0.75rem;
}

.course-name {
  font-size: 32px;
  font-weight: 700;
  margin: 0 0 1rem 0;
}

.course-meta {
  display: flex;
  gap: 1.5rem;
  font-size: 14px;
  opacity: 0.9;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.btn-white {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  background: white;
  color: #667eea;
  border: none;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-white:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.banner-progress {
  max-width: 400px;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  margin-bottom: 0.5rem;
  font-size: 14px;
}

.progress-info strong {
  font-size: 18px;
}

.progress-bar {
  height: 10px;
  background: rgba(255, 255, 255, 0.3);
  border-radius: 5px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: white;
  transition: width 0.3s ease;
}

/* ==================== 标签页导航 ==================== */
.tabs-nav {
  background: white;
  border-bottom: 1px solid #e8eaed;
  position: sticky;
  top: 64px;
  z-index: 10;
}

.tabs-container {
  max-width: 1400px;
  margin: 0 auto;
  padding: 0 2rem;
  display: flex;
  gap: 0.5rem;
}

.tab-button {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 1rem 1.5rem;
  border: none;
  background: transparent;
  color: #666;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  border-bottom: 3px solid transparent;
  transition: all 0.2s;
  position: relative;
}

.tab-button:hover {
  color: #1a1a1a;
  background: #f8f9ff;
}

.tab-button.active {
  color: #667eea;
  border-bottom-color: #667eea;
}

.tab-badge {
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  background: #f5222d;
  color: white;
  font-size: 12px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* ==================== 标签页内容 ==================== */
.tab-content {
  max-width: 1400px;
  margin: 0 auto;
  padding: 2rem;
}

/* ==================== 章节列表 ==================== */
.chapters-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.chapter-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.chapter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  cursor: pointer;
  transition: background 0.2s;
}

.chapter-header:hover {
  background: #f8f9ff;
}

.chapter-number {
  font-size: 12px;
  color: #667eea;
  font-weight: 600;
  margin-bottom: 0.5rem;
}

.chapter-title {
  font-size: 18px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 0.5rem 0;
}

.chapter-meta {
  font-size: 14px;
  color: #999;
}

.chapter-status {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 500;
}

.status-badge.completed {
  background: #52c41a15;
  color: #52c41a;
}

.status-badge.progress {
  background: #1890ff15;
  color: #1890ff;
}

.expand-icon {
  transition: transform 0.3s ease;
}

.expand-icon.rotated {
  transform: rotate(180deg);
}

/* ==================== 课时列表 ==================== */
.lessons-list {
  border-top: 1px solid #f0f0f0;
  padding: 0.5rem 0;
}

.lesson-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1rem 1.5rem;
  cursor: pointer;
  transition: background 0.2s;
}

.lesson-item:hover {
  background: #f8f9ff;
}

.lesson-icon {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: #f5f7fa;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #667eea;
  flex-shrink: 0;
}

.lesson-info {
  flex: 1;
}

.lesson-title {
  font-size: 15px;
  font-weight: 500;
  color: #1a1a1a;
  margin: 0 0 0.25rem 0;
}

.lesson-meta {
  font-size: 13px;
  color: #999;
}

.play-button {
  padding: 0.5rem 1rem;
  background: #667eea;
  color: white;
  border-radius: 20px;
  font-size: 13px;
  font-weight: 500;
}

/* ==================== 过渡动画 ==================== */
.expand-enter-active,
.expand-leave-active {
  transition: all 0.3s ease;
  overflow: hidden;
}

.expand-enter-from,
.expand-leave-to {
  opacity: 0;
  max-height: 0;
}

.expand-enter-to,
.expand-leave-from {
  opacity: 1;
  max-height: 1000px;
}

/* ==================== 考试网格 ==================== */
.exams-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 1.5rem;
}

.exam-card {
  background: white;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.exam-header {
  display: flex;
  justify-content: space-between;
  margin-bottom: 1rem;
}

.exam-type {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
  background: #667eea15;
  color: #667eea;
}

.exam-status {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.exam-status.available {
  background: #52c41a15;
  color: #52c41a;
}

.exam-status.completed {
  background: #00000015;
  color: #666;
}

.exam-title {
  font-size: 18px;
  font-weight: 600;
  margin: 0 0 1rem 0;
}

.exam-info {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}

.info-item {
  display: flex;
  font-size: 14px;
}

.info-item .label {
  color: #999;
  min-width: 80px;
}

.info-item .value {
  color: #1a1a1a;
}

.info-item .value.score {
  color: #667eea;
  font-weight: 600;
  font-size: 16px;
}

/* ==================== 成员列表 ==================== */
.members-header {
  display: flex;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.search-box {
  flex: 1;
  max-width: 400px;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0 1rem;
  background: white;
  border: 1.5px solid #e0e0e0;
  border-radius: 10px;
}

.search-box input {
  flex: 1;
  padding: 0.75rem 0;
  border: none;
  outline: none;
  font-size: 14px;
}

.members-list {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.member-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1.25rem 1.5rem;
  border-bottom: 1px solid #f0f0f0;
}

.member-item:last-child {
  border-bottom: none;
}

.member-avatar {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 18px;
}

.member-info {
  flex: 1;
}

.member-name {
  font-size: 15px;
  font-weight: 500;
  color: #1a1a1a;
  margin-bottom: 0.25rem;
}

.member-email {
  font-size: 13px;
  color: #999;
}

.member-role {
  font-size: 14px;
  color: #666;
}

.progress-mini {
  font-size: 14px;
  color: #667eea;
  font-weight: 500;
}

/* ==================== 文件列表 ==================== */
.files-list {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.file-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1.25rem 1.5rem;
  border-bottom: 1px solid #f0f0f0;
  transition: background 0.2s;
}

.file-item:hover {
  background: #f8f9ff;
}

.file-item:last-child {
  border-bottom: none;
}

.file-icon {
  font-size: 32px;
}

.file-info {
  flex: 1;
}

.file-name {
  font-size: 15px;
  font-weight: 500;
  color: #1a1a1a;
  margin-bottom: 0.25rem;
}

.file-meta {
  font-size: 13px;
  color: #999;
}

.btn-icon {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  border: none;
  background: #f5f7fa;
  color: #667eea;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-icon:hover {
  background: #667eea;
  color: white;
}

/* ==================== 空状态 ==================== */
.empty-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 4rem 2rem;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 1rem;
}

.empty-state h3 {
  font-size: 20px;
  font-weight: 600;
  margin: 0 0 0.5rem 0;
}

.empty-state p {
  font-size: 15px;
  color: #666;
  margin: 0 0 1.5rem 0;
}

/* ==================== 通用按钮 ==================== */
.btn-primary,
.btn-secondary {
  padding: 0.75rem 1.5rem;
  border-radius: 10px;
  border: none;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
  width: 100%;
}

.btn-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
}

.btn-primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.btn-secondary {
  background: white;
  color: #667eea;
  border: 1.5px solid #e0e0e0;
}

.btn-secondary:hover {
  border-color: #667eea;
  background: #f8f9ff;
}

/* ==================== 响应式 ==================== */
@media (max-width: 768px) {
  .course-header {
    flex-direction: column;
    gap: 1rem;
  }

  .tabs-container {
    overflow-x: auto;
    padding: 0 1rem;
  }

  .tab-content {
    padding: 1rem;
  }

  .exams-grid {
    grid-template-columns: 1fr;
  }

  .members-header {
    flex-direction: column;
  }

  .search-box {
    max-width: none;
  }
}
</style>
