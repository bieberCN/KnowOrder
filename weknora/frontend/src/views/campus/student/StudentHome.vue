<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { studentAPI, normalizeSchedules, isNotReady, type CampusCourse, type Exam, type ScheduleSlot, type GradeRow } from '@/api/campus/student'
import StudentNav from '@/components/campus/StudentNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const courses = ref<CampusCourse[]>([])
const exams = ref<Exam[]>([])
const slots = ref<ScheduleSlot[]>([])
const schedulesReady = ref(true)
const grades = ref<GradeRow[]>([])
const gradesReady = ref(true)

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const enrollmentLabel = (s: string) => ({ pending: '待审核', active: '已加入', rejected: '未通过', revoked: '已移出' }[s] || '课程')
const stateLabel: Record<string, string> = { draft: '草稿', published: '进行中', closed: '待阅卷', grades_submitted: '待教务发布', released: '成绩已发布' }
const attemptLabel: Record<string, string> = { assigned: '待开始', started: '作答中', submitted: '已交卷', graded: '已评阅', absent: '缺考' }

const activeCourses = computed(() => courses.value.filter(c => c.enrollment_status === 'active'))
const runningExams = computed(() => exams.value.filter(e => e.state === 'published' && (e.attempt_state === 'assigned' || e.attempt_state === 'started')))
const releasedCount = computed(() => exams.value.filter(e => e.state === 'released').length)

const weekdayNow = (new Date().getDay() + 6) % 7 + 1
const todaySlots = computed(() => slots.value.filter(s => s.weekday === weekdayNow).sort((a, b) => a.start_section - b.start_section))
const recentGrades = computed(() => (grades.value || []).slice(0, 5))

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''; notice.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function load() {
  await campus.load()
  courses.value = await studentAPI.courses()
  // 进行中考试：并行拉取各课程试卷列表（有选课身份才会返回）
  const results = await Promise.allSettled(activeCourses.value.slice(0, 8).map(c => studentAPI.courseExams(c.id)))
  exams.value = results.flatMap(r => (r.status === 'fulfilled' ? r.value : []))
  // 课表与成绩为 P2 接口：404 时展示"部署中"空状态，不报错
  const s = await studentAPI.schedules()
  if (isNotReady(s)) { schedulesReady.value = false; slots.value = [] } else { schedulesReady.value = true; slots.value = normalizeSchedules(s) }
  const g = await studentAPI.grades()
  if (isNotReady(g)) { gradesReady.value = false; grades.value = [] } else { gradesReady.value = true; grades.value = g || [] }
}

function switchPortal(p: string) {
  campus.choose(p as any)
  const home = p === 'teacher' ? '/platform/campus/teacher' : p === 'academic' ? '/platform/campus' : '/platform/campus/student'
  router.push(home).catch(() => {})
}

function openCourse(c: CampusCourse) { router.push('/platform/campus/courses/' + c.id).catch(() => {}) }

onMounted(() => run(load))
</script>

<template>
  <div class="campus-app">
    <header class="campus-top">
      <div>
        <p class="campus-date">湘潭理工学院 · KnowOrder 教学空间</p>
        <h1>我的学习</h1>
        <p>课程、课表、考试与成绩，在一处收拢你的学习进度。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <StudentNav active="home" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(load)">重试</button></div>
    <p v-if="busy" class="campus-loading">正在加载…</p>

    <section class="home-stats">
      <div class="stat-card"><strong>{{ activeCourses.length }}</strong><span>在学课程</span></div>
      <div class="stat-card"><strong>{{ runningExams.length }}</strong><span>进行中考试</span></div>
      <div class="stat-card"><strong>{{ releasedCount }}</strong><span>已发布成绩</span></div>
      <div class="stat-card"><strong>{{ gradesReady ? grades.length : '—' }}</strong><span>成绩记录</span></div>
    </section>

    <section class="campus-course-section">
      <div class="campus-section-title">
        <div><h2>我的课程</h2><p class="muted">{{ courses.length }} 个关联课程</p></div>
        <button class="text-button" @click="router.push('/platform/campus/student/courses')">查看全部课程</button>
      </div>
      <div v-if="busy" class="campus-empty">正在加载课程…</div>
      <div v-else-if="!courses.length" class="campus-empty">
        <span class="empty-mark">▤</span>
        <h3>还没有加入任何课程</h3>
        <p>使用教师提供的邀请码加入课程，即可查看资料与参加考试。</p>
        <button class="primary" @click="router.push('/platform/campus/join')">加入课程</button>
      </div>
      <div v-else class="campus-course-grid">
        <button v-for="c in courses.slice(0, 6)" :key="c.id" class="campus-course-card" @click="openCourse(c)">
          <div class="course-card-top"><span class="course-monogram">{{ c.name.slice(0, 1) }}</span><t-tag size="small" variant="light" :theme="c.enrollment_status === 'active' ? 'success' : 'warning'">{{ enrollmentLabel(c.enrollment_status) }}</t-tag></div>
          <h3>{{ c.name }}</h3>
          <p>{{ c.code }} · {{ c.term }}</p>
          <footer><span>{{ c.teacher_name || '授课教师待确认' }}</span><span>{{ c.class_name || '课程空间' }}</span></footer>
        </button>
      </div>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><h2>今日课表</h2><p class="muted">按星期展示，数据由排课模块提供</p></div>
        <button class="text-button" @click="router.push('/platform/campus/student/timetable')">完整课表</button>
      </div>
      <template v-if="!schedulesReady">
        <div class="not-ready"><span class="empty-mark">▦</span><div><h3>排课模块后端部署中</h3><p>课表数据接口尚未上线，正式排课后自动展示在此处。</p></div></div>
      </template>
      <template v-else-if="!todaySlots.length">
        <div class="campus-empty"><span class="empty-mark">▦</span><h3>今天没有排课</h3><p>课表按星期与节次展示，查看完整课表确认下一节课。</p><button @click="router.push('/platform/campus/student/timetable')">查看完整课表</button></div>
      </template>
      <ul v-else class="today-list">
        <li v-for="s in todaySlots" :key="(s.id || '') + s.weekday + s.start_section + (s.course_name || '')">
          <strong>{{ s.course_name || s.name }}</strong>
          <span>第 {{ s.start_section }}{{ s.end_section !== s.start_section ? '—' + s.end_section : '' }} 节 · {{ s.location || '地点待定' }}</span>
          <small v-if="s.teacher_name">{{ s.teacher_name }}</small>
        </li>
      </ul>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><h2>最近成绩</h2><p class="muted">正式成绩由教务发布后在此显示</p></div>
        <button class="text-button" @click="router.push('/platform/campus/student/grades')">成绩与学分</button>
      </div>
      <template v-if="!gradesReady">
        <div class="not-ready"><span class="empty-mark">▥</span><div><h3>成绩模块后端部署中</h3><p>成绩与学分接口尚未上线，发布后自动同步。</p></div></div>
      </template>
      <div v-else-if="recentGrades.length" class="campus-table-wrap">
        <table><thead><tr><th>课程</th><th>学期</th><th>类别</th><th>成绩</th></tr></thead>
          <tbody><tr v-for="(g, i) in recentGrades" :key="i">
            <td>{{ g.course_name || g.name || '—' }}</td>
            <td>{{ g.term || g.semester || '—' }}</td>
            <td>{{ g.kind || g.type || '—' }}</td>
            <td><strong>{{ g.score ?? g.grade ?? '—' }}</strong></td>
          </tr></tbody>
        </table>
      </div>
      <p v-else class="muted">暂无正式成绩。参加考试并等待教师评阅、教务发布。</p>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.home-stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 14px; margin-bottom: 26px; }
.stat-card { background: #fff; border: 1px solid #e2e7ed; border-radius: 9px; padding: 18px 20px; }
.stat-card strong { display: block; font-size: 26px; color: #21374e; }
.stat-card span { font-size: 13px; color: #697b8e; }
.today-list { list-style: none; margin: 0; padding: 0; }
.today-list li { display: flex; flex-wrap: wrap; gap: 14px; align-items: baseline; padding: 12px 0; border-top: 1px dashed #e2e7ed; }
.today-list li:first-child { border-top: 0; }
.today-list strong { color: #21374e; min-width: 180px; }
.today-list span { color: #ac272a; font-size: 13px; }
.today-list small { color: #697b8e; font-size: 12px; }
.not-ready { display: flex; gap: 16px; align-items: flex-start; padding: 18px; background: #faf6f2; border: 1px dashed #d8c6b8; border-radius: 9px; }
.not-ready h3 { margin: 0 0 4px; color: #8f2428; font-size: 15px; }
.not-ready p { margin: 0; color: #697b8e; font-size: 13px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
