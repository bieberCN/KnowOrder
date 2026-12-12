<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { teacherAPI, isNotReady, normalizeSchedules, type CampusCourse, type Exam, type Attempt, type ScheduleSlot } from '@/api/campus/teacher'
import TeacherNav from '@/components/campus/TeacherNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const courses = ref<CampusCourse[]>([])
const examsByCourse = ref<Record<string, Exam[]>>({})
const attemptsByExam = ref<Record<string, Attempt[]>>({})
const slots = ref<ScheduleSlot[]>([])
const scheduleReady = ref(true)

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const stateLabel: Record<string, string> = { draft: '草稿', published: '已分发', closed: '待阅卷', grades_submitted: '待教务发布', released: '成绩已发布' }

const allExams = computed(() => Object.values(examsByCourse.value).flat())
const publishedCount = computed(() => allExams.value.filter(e => e.state === 'published').length)
const closedCount = computed(() => allExams.value.filter(e => e.state === 'closed').length)
const pendingReview = computed(() =>
  allExams.value
    .filter(e => e.state === 'closed')
    .flatMap(e => attemptsByExam.value[e.id] || [])
    .filter(a => a.state === 'submitted')
)
const reviewByExam = computed(() => {
  const map: Record<string, number> = {}
  for (const e of allExams.value.filter(x => x.state === 'closed')) {
    map[e.id] = (attemptsByExam.value[e.id] || []).filter(a => a.state === 'submitted').length
  }
  return map
})

const weekdayNow = (new Date().getDay() + 6) % 7 + 1
const todaySlots = computed(() => slots.value.filter(s => s.weekday === weekdayNow).sort((a, b) => a.start_section - b.start_section))

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function load() {
  await campus.load()
  courses.value = await teacherAPI.courses()
  for (const c of courses.value) {
    try {
      const list = await teacherAPI.courseExams(c.id)
      examsByCourse.value[c.id] = list
      for (const e of list.filter(x => x.state === 'closed')) {
        try { attemptsByExam.value[e.id] = await teacherAPI.examAttempts(e.id) } catch { attemptsByExam.value[e.id] = [] }
      }
    } catch { examsByCourse.value[c.id] = [] }
  }
  const s = await teacherAPI.schedules()
  if (isNotReady(s)) { scheduleReady.value = false; slots.value = [] } else { scheduleReady.value = true; slots.value = normalizeSchedules(s) }
}

function switchPortal(p: string) {
  campus.choose(p as any)
  const home = p === 'teacher' ? '/platform/campus/teacher' : p === 'academic' ? '/platform/campus' : '/platform/campus/student'
  router.push(home).catch(() => {})
}

onMounted(() => run(load))
</script>

<template>
  <div class="campus-app">
    <header class="campus-top">
      <div>
        <p class="campus-date">湘潭理工学院 · KnowOrder 教学空间</p>
        <h1>我的教学</h1>
        <p>任教课程、试卷分发与待评阅工作，一处掌握。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <TeacherNav active="home" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(load)">重试</button></div>
    <p v-if="busy" class="campus-loading">正在加载…</p>

    <section class="home-stats">
      <div class="stat-card"><strong>{{ courses.length }}</strong><span>任教课程</span></div>
      <div class="stat-card"><strong>{{ publishedCount }}</strong><span>进行中考试</span></div>
      <div class="stat-card"><strong class="accent">{{ pendingReview.length }}</strong><span>待评阅答卷</span></div>
      <div class="stat-card"><strong>{{ closedCount }}</strong><span>待处理阅卷</span></div>
    </section>

    <section class="campus-course-section">
      <div class="campus-section-title">
        <div><h2>任教课程</h2><p class="muted">{{ courses.length }} 门课程</p></div>
        <button class="text-button" @click="router.push('/platform/campus/teacher/materials')">备课与资料</button>
      </div>
      <div v-if="busy" class="campus-empty">正在加载课程…</div>
      <div v-else-if="!courses.length" class="campus-empty">
        <span class="empty-mark">▤</span>
        <h3>暂无任教课程</h3>
        <p>任教课程由教务在课程空间中分配，也可直接创建课程空间。</p>
        <button class="primary" @click="router.push('/platform/campus/courses')">前往课程空间</button>
      </div>
      <div v-else class="campus-course-grid">
        <button v-for="c in courses.slice(0, 6)" :key="c.id" class="campus-course-card" @click="router.push('/platform/campus/courses/' + c.id)">
          <div class="course-card-top"><span class="course-monogram">{{ c.name.slice(0, 1) }}</span><t-tag size="small" variant="light" theme="primary">任教</t-tag></div>
          <h3>{{ c.name }}</h3>
          <p>{{ c.code }} · {{ c.term }}</p>
          <footer><span>{{ c.class_name || '课程空间' }}</span><span>进入课程</span></footer>
        </button>
      </div>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><h2>待评阅</h2><p class="muted">考试结束收卷后，简答题需要评阅</p></div>
        <button class="text-button" @click="router.push('/platform/campus/teacher/exams')">题库与考试</button>
      </div>
      <div v-if="!pendingReview.length" class="campus-empty">
        <span class="empty-mark">▣</span>
        <h3>暂无待评阅答卷</h3>
        <p>结束考试并收卷后，待评阅的简答答卷会汇总在这里。</p>
        <button @click="router.push('/platform/campus/exams')">查看考试工作台</button>
      </div>
      <div v-else class="campus-table-wrap">
        <table><thead><tr><th>试卷</th><th>课程</th><th>待评阅</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="e in allExams.filter(x => reviewByExam[x.id])" :key="e.id">
              <td>{{ e.title }}</td>
              <td>{{ courses.find(c => c.id === e.course_id)?.name || e.course_id }}</td>
              <td><strong>{{ reviewByExam[e.id] }}</strong> 份</td>
              <td><button class="primary" @click="router.push('/platform/campus/exams/' + e.id)">去评阅</button></td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title"><div><h2>今日课表</h2><p class="muted">排课模块提供</p></div></div>
      <div v-if="!scheduleReady" class="not-ready"><span class="empty-mark">▦</span><div><h3>排课模块后端部署中</h3><p>教师课表接口尚未上线，正式排课后自动展示。</p></div></div>
      <p v-else-if="!todaySlots.length" class="muted">今天没有排课。</p>
      <ul v-else class="today-list">
        <li v-for="s in todaySlots" :key="(s.id || '') + s.weekday + s.start_section + (s.course_name || '')">
          <strong>{{ s.course_name || s.name }}</strong>
          <span>第 {{ s.start_section }}{{ s.end_section !== s.start_section ? '—' + s.end_section : '' }} 节 · {{ s.location || '地点待定' }}</span>
        </li>
      </ul>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.home-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 14px; margin-bottom: 26px; }
.stat-card { background: #fff; border: 1px solid #e2e7ed; border-radius: 9px; padding: 18px 20px; }
.stat-card strong { display: block; font-size: 26px; color: #21374e; }
.stat-card strong.accent { color: #ac272a; }
.stat-card span { font-size: 13px; color: #697b8e; }
.today-list { list-style: none; margin: 0; padding: 0; }
.today-list li { display: flex; flex-wrap: wrap; gap: 14px; align-items: baseline; padding: 12px 0; border-top: 1px dashed #e2e7ed; }
.today-list li:first-child { border-top: 0; }
.today-list strong { color: #21374e; min-width: 180px; }
.today-list span { color: #ac272a; font-size: 13px; }
.not-ready { display: flex; gap: 16px; align-items: flex-start; padding: 18px; background: #faf6f2; border: 1px dashed #d8c6b8; border-radius: 9px; }
.not-ready h3 { margin: 0 0 4px; color: #8f2428; font-size: 15px; }
.not-ready p { margin: 0; color: #697b8e; font-size: 13px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
