<template>
  <div class="courses-page">
    <!-- 页面头部 -->
    <div class="page-header">
      <div class="header-left">
        <h1 class="page-title">{{ pageTitle }}</h1>
        <p class="page-subtitle">{{ pageSubtitle }}</p>
      </div>
      <div class="header-actions">
        <button v-if="canCreateCourse" @click="showCreateDialog = true" class="btn-primary">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <line x1="12" y1="5" x2="12" y2="19"/><line x1="5" y1="12" x2="19" y2="12"/>
          </svg>
          创建课程
        </button>
        <button v-if="isStudent" @click="showJoinDialog = true" class="btn-secondary">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="8.5" cy="7" r="4"/>
            <line x1="20" y1="8" x2="20" y2="14"/><line x1="23" y1="11" x2="17" y2="11"/>
          </svg>
          加入课程
        </button>
      </div>
    </div>

    <!-- 筛选和搜索 -->
    <div class="filters-bar">
      <div class="search-box">
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/>
        </svg>
        <input
          v-model="searchQuery"
          type="text"
          placeholder="搜索课程名称或代码..."
          class="search-input"
        >
      </div>

      <div class="filters">
        <select v-model="filterSemester" class="filter-select">
          <option value="">全部学期</option>
          <option value="2026-2027-1">2026-2027 第一学期</option>
          <option value="2026-2027-2">2026-2027 第二学期</option>
        </select>

        <select v-if="!isStudent" v-model="filterStatus" class="filter-select">
          <option value="">全部状态</option>
          <option value="active">进行中</option>
          <option value="completed">已完成</option>
          <option value="draft">草稿</option>
        </select>

        <div class="view-toggle">
          <button
            @click="viewMode = 'grid'"
            :class="{ active: viewMode === 'grid' }"
            class="view-btn"
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="3" width="7" height="7"/><rect x="14" y="3" width="7" height="7"/>
              <rect x="14" y="14" width="7" height="7"/><rect x="3" y="14" width="7" height="7"/>
            </svg>
          </button>
          <button
            @click="viewMode = 'list'"
            :class="{ active: viewMode === 'list' }"
            class="view-btn"
          >
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="8" y1="6" x2="21" y2="6"/><line x1="8" y1="12" x2="21" y2="12"/>
              <line x1="8" y1="18" x2="21" y2="18"/><line x1="3" y1="6" x2="3.01" y2="6"/>
              <line x1="3" y1="12" x2="3.01" y2="12"/><line x1="3" y1="18" x2="3.01" y2="18"/>
            </svg>
          </button>
        </div>
      </div>
    </div>

    <!-- 课程网格视图 -->
    <div v-if="viewMode === 'grid'" class="courses-grid">
      <div
        v-for="course in filteredCourses"
        :key="course.id"
        class="course-card"
        @click="enterCourse(course.id)"
      >
        <!-- 课程封面 -->
        <div class="course-cover" :style="{ background: getCourseGradient(course.id) }">
          <div class="course-cover-content">
            <span class="course-code">{{ course.code }}</span>
            <span v-if="course.students" class="course-badge">{{ course.students }}人</span>
          </div>
        </div>

        <!-- 课程信息 -->
        <div class="course-body">
          <h3 class="course-title">{{ course.name }}</h3>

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
          </div>

          <!-- 进度条（学生端） -->
          <div v-if="isStudent && course.progress !== undefined" class="course-progress">
            <div class="progress-header">
              <span>学习进度</span>
              <strong>{{ course.progress }}%</strong>
            </div>
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: course.progress + '%' }"></div>
            </div>
          </div>

          <!-- 统计信息（教师端） -->
          <div v-if="!isStudent" class="course-stats">
            <div class="stat">
              <span class="stat-label">章节</span>
              <span class="stat-value">{{ course.chapters || 8 }}</span>
            </div>
            <div class="stat">
              <span class="stat-label">作业</span>
              <span class="stat-value">{{ course.assignments || 12 }}</span>
            </div>
            <div class="stat">
              <span class="stat-label">考试</span>
              <span class="stat-value">{{ course.exams || 3 }}</span>
            </div>
          </div>
        </div>

        <!-- 课程操作 -->
        <div class="course-footer">
          <button class="btn-enter">
            进入课程
            <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="5" y1="12" x2="19" y2="12"/><polyline points="12 5 19 12 12 19"/>
            </svg>
          </button>
        </div>
      </div>

      <!-- 空状态 -->
      <div v-if="!filteredCourses.length" class="empty-state-card">
        <div class="empty-icon">📚</div>
        <h3>暂无课程</h3>
        <p v-if="isStudent">使用教师提供的邀请链接加入课程</p>
        <p v-else>点击"创建课程"开始授课</p>
        <button v-if="isStudent" @click="showJoinDialog = true" class="btn-primary">
          加入课程
        </button>
        <button v-else @click="showCreateDialog = true" class="btn-primary">
          创建课程
        </button>
      </div>
    </div>

    <!-- 课程列表视图 -->
    <div v-if="viewMode === 'list'" class="courses-list">
      <div class="list-header">
        <div class="col-name">课程名称</div>
        <div class="col-teacher">授课教师/班级</div>
        <div class="col-semester">学期</div>
        <div class="col-progress">进度/状态</div>
        <div class="col-actions">操作</div>
      </div>

      <div
        v-for="course in filteredCourses"
        :key="course.id"
        class="list-row"
        @click="enterCourse(course.id)"
      >
        <div class="col-name">
          <div class="course-icon" :style="{ background: getCourseGradient(course.id) }">
            {{ course.code }}
          </div>
          <div>
            <div class="course-name">{{ course.name }}</div>
            <div class="course-code-text">{{ course.code }}</div>
          </div>
        </div>
        <div class="col-teacher">{{ course.teacher || course.class }}</div>
        <div class="col-semester">{{ course.semester }}</div>
        <div class="col-progress">
          <div v-if="isStudent" class="progress-inline">
            <div class="progress-bar-inline">
              <div class="progress-fill-inline" :style="{ width: course.progress + '%' }"></div>
            </div>
            <span>{{ course.progress }}%</span>
          </div>
          <span v-else class="status-badge" :class="course.status">
            {{ getStatusText(course.status) }}
          </span>
        </div>
        <div class="col-actions">
          <button @click.stop="enterCourse(course.id)" class="btn-link">
            进入 →
          </button>
        </div>
      </div>

      <!-- 空状态 -->
      <div v-if="!filteredCourses.length" class="empty-state-list">
        <p>没有找到匹配的课程</p>
      </div>
    </div>

    <!-- 创建课程对话框 -->
    <t-dialog
      v-model:visible="showCreateDialog"
      header="创建课程"
      width="600px"
      @confirm="handleCreateCourse"
    >
      <t-form :data="createForm" ref="createFormRef">
        <t-form-item label="课程名称" name="name">
          <t-input v-model="createForm.name" placeholder="例如：C语言程序设计" />
        </t-form-item>
        <t-form-item label="课程代码" name="code">
          <t-input v-model="createForm.code" placeholder="例如：CS101" />
        </t-form-item>
        <t-form-item label="班级" name="class">
          <t-select v-model="createForm.class" placeholder="选择班级">
            <t-option value="2601班" label="2601班" />
            <t-option value="2602班" label="2602班" />
          </t-select>
        </t-form-item>
        <t-form-item label="学期" name="semester">
          <t-select v-model="createForm.semester">
            <t-option value="2026-2027-1" label="2026-2027 第一学期" />
            <t-option value="2026-2027-2" label="2026-2027 第二学期" />
          </t-select>
        </t-form-item>
      </t-form>
    </t-dialog>

    <!-- 加入课程对话框 -->
    <t-dialog
      v-model:visible="showJoinDialog"
      header="加入课程"
      width="500px"
      @confirm="handleJoinCourse"
    >
      <t-form :data="joinForm" ref="joinFormRef">
        <t-form-item label="邀请码" name="code">
          <t-input
            v-model="joinForm.code"
            placeholder="输入教师提供的邀请码"
          />
        </t-form-item>
        <div class="dialog-hint">
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <circle cx="12" cy="12" r="10"/><path d="M12 16v-4M12 8h.01"/>
          </svg>
          <span>请联系您的授课教师获取邀请码</span>
        </div>
      </t-form>
    </t-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { campusAPI } from '@/api/campus'
import { MessagePlugin } from 'tdesign-vue-next'

const router = useRouter()
const campus = useCampusStore()

// 状态
const viewMode = ref<'grid' | 'list'>('grid')
const searchQuery = ref('')
const filterSemester = ref('')
const filterStatus = ref('')
const showCreateDialog = ref(false)
const showJoinDialog = ref(false)

// 表单
const createForm = ref({
  name: '',
  code: '',
  class: '',
  semester: '2026-2027-1'
})

const joinForm = ref({
  code: ''
})

// 课程数据
const courses = ref([
  {
    id: '1',
    name: 'C语言程序设计',
    code: 'CS101',
    teacher: '王老师',
    class: '2601班',
    semester: '2026-2027 第一学期',
    progress: 70,
    students: 45,
    chapters: 8,
    assignments: 12,
    exams: 3,
    status: 'active'
  },
  {
    id: '2',
    name: '数据结构',
    code: 'CS102',
    teacher: '李老师',
    class: '2602班',
    semester: '2026-2027 第一学期',
    progress: 45,
    students: 38,
    chapters: 10,
    assignments: 15,
    exams: 2,
    status: 'active'
  },
  {
    id: '3',
    name: '算法设计',
    code: 'CS201',
    teacher: '张老师',
    class: '2601班',
    semester: '2026-2027 第一学期',
    progress: 30,
    students: 42,
    chapters: 6,
    assignments: 10,
    exams: 2,
    status: 'active'
  }
])

// 计算属性
const isStudent = computed(() => campus.portal === 'student')
const canCreateCourse = computed(() => ['teacher', 'academic'].includes(campus.portal))

const pageTitle = computed(() => {
  if (isStudent.value) return '我的课程'
  if (campus.portal === 'teacher') return '授课管理'
  return '课程管理'
})

const pageSubtitle = computed(() => {
  if (isStudent.value) return `共 ${filteredCourses.value.length} 门课程`
  return `本学期共 ${filteredCourses.value.length} 门课程`
})

const filteredCourses = computed(() => {
  let result = courses.value

  // 搜索过滤
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    result = result.filter(c =>
      c.name.toLowerCase().includes(query) ||
      c.code.toLowerCase().includes(query)
    )
  }

  // 学期过滤
  if (filterSemester.value) {
    result = result.filter(c => c.semester.includes(filterSemester.value))
  }

  // 状态过滤
  if (filterStatus.value) {
    result = result.filter(c => c.status === filterStatus.value)
  }

  return result
})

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

const getStatusText = (status: string) => {
  const map: Record<string, string> = {
    active: '进行中',
    completed: '已完成',
    draft: '草稿'
  }
  return map[status] || status
}

const enterCourse = (id: string) => {
  router.push(`/campus/course/${id}`)
}

const handleCreateCourse = async () => {
  try {
    // 调用创建 API
    // await campusAPI.createCourse(createForm.value)
    MessagePlugin.success('课程创建成功')
    showCreateDialog.value = false
    // 刷新列表
  } catch (error: any) {
    MessagePlugin.error(error.message || '创建失败')
  }
}

const handleJoinCourse = async () => {
  try {
    // 调用加入 API
    // await campusAPI.joinCourse(joinForm.value.code)
    MessagePlugin.success('加入课程成功')
    showJoinDialog.value = false
    // 刷新列表
  } catch (error: any) {
    MessagePlugin.error(error.message || '加入失败')
  }
}

// 初始化
onMounted(async () => {
  // 加载课程列表
  try {
    // const data = await campusAPI.getCourses()
    // courses.value = data
  } catch (error) {
    console.error('加载课程失败:', error)
  }
})
</script>

<style scoped>
/* ==================== 页面头部 ==================== */
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 2rem;
}

.page-title {
  font-size: 28px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 0.5rem 0;
}

.page-subtitle {
  font-size: 15px;
  color: #666;
  margin: 0;
}

.header-actions {
  display: flex;
  gap: 1rem;
}

.btn-primary,
.btn-secondary {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.75rem 1.5rem;
  border-radius: 10px;
  border: none;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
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

/* ==================== 筛选栏 ==================== */
.filters-bar {
  display: flex;
  gap: 1rem;
  margin-bottom: 2rem;
  align-items: center;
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
  transition: all 0.2s;
}

.search-box:focus-within {
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.search-box svg {
  color: #999;
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  padding: 0.75rem 0;
  border: none;
  outline: none;
  font-size: 14px;
}

.filters {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-left: auto;
}

.filter-select {
  padding: 0.75rem 1rem;
  border: 1.5px solid #e0e0e0;
  border-radius: 10px;
  font-size: 14px;
  outline: none;
  cursor: pointer;
  transition: all 0.2s;
}

.filter-select:hover {
  border-color: #667eea;
}

.view-toggle {
  display: flex;
  gap: 0.25rem;
  padding: 4px;
  background: #f5f7fa;
  border-radius: 8px;
}

.view-btn {
  padding: 0.5rem;
  border: none;
  background: transparent;
  color: #666;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  align-items: center;
}

.view-btn:hover {
  color: #1a1a1a;
}

.view-btn.active {
  background: white;
  color: #667eea;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.08);
}

/* ==================== 课程网格 ==================== */
.courses-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 1.5rem;
}

.course-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  cursor: pointer;
}

.course-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.course-cover {
  height: 140px;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

.course-cover-content {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1.5rem;
  color: white;
}

.course-code {
  font-size: 24px;
  font-weight: 700;
}

.course-badge {
  background: rgba(255, 255, 255, 0.3);
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 13px;
  font-weight: 500;
}

.course-body {
  padding: 1.5rem;
}

.course-title {
  font-size: 18px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 1rem 0;
}

.course-meta {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  margin-bottom: 1rem;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 14px;
  color: #666;
}

.meta-item svg {
  flex-shrink: 0;
}

.course-progress {
  margin-top: 1rem;
}

.progress-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.5rem;
  font-size: 13px;
}

.progress-header strong {
  color: #667eea;
  font-size: 14px;
}

.progress-bar {
  height: 8px;
  background: #f5f7fa;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #667eea 0%, #764ba2 100%);
  transition: width 0.3s ease;
}

.course-stats {
  display: flex;
  gap: 1.5rem;
  padding-top: 1rem;
  border-top: 1px solid #f0f0f0;
}

.stat {
  text-align: center;
}

.stat-label {
  display: block;
  font-size: 12px;
  color: #999;
  margin-bottom: 0.25rem;
}

.stat-value {
  display: block;
  font-size: 18px;
  font-weight: 600;
  color: #667eea;
}

.course-footer {
  padding: 0 1.5rem 1.5rem;
}

.btn-enter {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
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

/* ==================== 列表视图 ==================== */
.courses-list {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.list-header {
  display: grid;
  grid-template-columns: 2fr 1.5fr 1.5fr 1fr 1fr;
  gap: 1rem;
  padding: 1rem 1.5rem;
  background: #f5f7fa;
  font-size: 13px;
  font-weight: 600;
  color: #666;
  border-bottom: 1px solid #e0e0e0;
}

.list-row {
  display: grid;
  grid-template-columns: 2fr 1.5fr 1.5fr 1fr 1fr;
  gap: 1rem;
  padding: 1.25rem 1.5rem;
  border-bottom: 1px solid #f0f0f0;
  align-items: center;
  cursor: pointer;
  transition: background 0.2s;
}

.list-row:hover {
  background: #f8f9ff;
}

.list-row:last-child {
  border-bottom: none;
}

.col-name {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.course-icon {
  width: 48px;
  height: 48px;
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-weight: 600;
  font-size: 12px;
  flex-shrink: 0;
}

.course-name {
  font-size: 15px;
  font-weight: 500;
  color: #1a1a1a;
  margin-bottom: 0.25rem;
}

.course-code-text {
  font-size: 13px;
  color: #999;
}

.progress-inline {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.progress-bar-inline {
  flex: 1;
  height: 6px;
  background: #f5f7fa;
  border-radius: 3px;
  overflow: hidden;
  max-width: 100px;
}

.progress-fill-inline {
  height: 100%;
  background: #667eea;
  transition: width 0.3s ease;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 12px;
  font-weight: 500;
}

.status-badge.active {
  background: #52c41a15;
  color: #52c41a;
}

.status-badge.completed {
  background: #1890ff15;
  color: #1890ff;
}

.status-badge.draft {
  background: #00000015;
  color: #666;
}

.btn-link {
  color: #667eea;
  background: none;
  border: none;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.2s;
}

.btn-link:hover {
  text-decoration: underline;
}

/* ==================== 空状态 ==================== */
.empty-state-card {
  grid-column: 1 / -1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 4rem 2rem;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.empty-icon {
  font-size: 64px;
  margin-bottom: 1rem;
}

.empty-state-card h3 {
  font-size: 20px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 0.5rem 0;
}

.empty-state-card p {
  font-size: 15px;
  color: #666;
  margin: 0 0 1.5rem 0;
}

.empty-state-list {
  padding: 3rem;
  text-align: center;
  color: #999;
}

/* ==================== 对话框 ==================== */
.dialog-hint {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 1rem;
  background: #f8f9ff;
  border-radius: 8px;
  color: #667eea;
  font-size: 13px;
  margin-top: 1rem;
}

.dialog-hint svg {
  flex-shrink: 0;
}

/* ==================== 响应式 ==================== */
@media (max-width: 768px) {
  .page-header {
    flex-direction: column;
    gap: 1rem;
  }

  .header-actions {
    width: 100%;
    flex-direction: column;
  }

  .filters-bar {
    flex-direction: column;
  }

  .search-box {
    max-width: none;
  }

  .filters {
    width: 100%;
    margin-left: 0;
  }

  .courses-grid {
    grid-template-columns: 1fr;
  }

  .courses-list {
    overflow-x: auto;
  }

  .list-header,
  .list-row {
    min-width: 800px;
  }
}
</style>
