<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { studentAPI, isNotReady, type CampusCourse, type Exam, type GradeRow, type CreditSummary } from '@/api/campus/student'
import StudentNav from '@/components/campus/StudentNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const courses = ref<CampusCourse[]>([])
const examMap = ref<Record<string, Exam[]>>({})
const grades = ref<GradeRow[]>([])
const gradesReady = ref(true)
const credits = ref<CreditSummary | null>(null)
const creditsReady = ref(true)
const scoreDetail = ref<{ examId: string; score?: number; state?: string } | null>(null)

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const stateLabel: Record<string, string> = { draft: '草稿', published: '已分发', closed: '待阅卷', grades_submitted: '待教务发布', released: '成绩已发布' }
const stateTheme: Record<string, string> = { draft: 'default', published: 'primary', closed: 'warning', grades_submitted: 'warning', released: 'success' }
const attemptLabel: Record<string, string> = { assigned: '待开始', started: '作答中', submitted: '已交卷', graded: '已评阅', absent: '缺考' }

const examGroups = computed(() =>
  courses.value
    .filter(c => (examMap.value[c.id] || []).length)
    .map(c => ({ course: c, exams: examMap.value[c.id] || [] }))
)
const earned = computed(() => Number(credits.value?.earned ?? 0))
const required = computed(() => Number(credits.value?.required ?? 0))
const creditPercent = computed(() => (required.value > 0 ? Math.min(100, Math.round((earned.value / required.value) * 100)) : 0))

function fmt(s: string) { const d = new Date(s); return isNaN(d.getTime()) ? s : d.toLocaleString() }

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function load() {
  await campus.load()
  courses.value = await studentAPI.courses()
  const actives = courses.value.filter(c => c.enrollment_status === 'active')
  for (const c of actives) {
    try { examMap.value[c.id] = await studentAPI.courseExams(c.id) } catch { examMap.value[c.id] = [] }
  }
  const g = await studentAPI.grades()
  if (isNotReady(g)) { gradesReady.value = false; grades.value = [] } else { gradesReady.value = true; grades.value = g || [] }
  const cr = await studentAPI.credits()
  if (isNotReady(cr)) { creditsReady.value = false; credits.value = null } else { creditsReady.value = true; credits.value = cr as CreditSummary }
}

async function startExam(e: Exam) {
  await run(async () => {
    await studentAPI.startExam(e.id)
    notice.value = '考试已开始，注意剩余时间'
    router.push('/platform/campus/exams/' + e.id).catch(() => {})
  })
}

async function showScore(e: Exam) {
  await run(async () => {
    const d = await studentAPI.examDetail(e.id)
    scoreDetail.value = { examId: e.id, score: d.attempt?.score, state: d.attempt?.state }
  })
}

function examAction(e: Exam) {
  if (e.state === 'published' && e.attempt_state === 'assigned') return 'start'
  if (e.state === 'published' && e.attempt_state === 'started') return 'continue'
  if (e.state === 'released') return 'score'
  return 'none'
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
        <h1>考试与成绩</h1>
        <p>参加考试、跟踪评阅进度，查看正式成绩与学分。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <StudentNav active="grades" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(load)">重试</button></div>
    <div v-if="notice" class="campus-alert" role="status">{{ notice }}</div>
    <p v-if="busy" class="campus-loading">正在加载…</p>

    <section class="campus-panel">
      <div class="campus-section-title"><div><span class="campus-eyebrow">ASSESSMENT</span><h2 style="margin-top:10px">我的考试</h2></div><button class="text-button" @click="router.push('/platform/campus/exams')">进入考试工作台</button></div>
      <div v-if="!examGroups.length" class="campus-empty">
        <span class="empty-mark">▤</span>
        <h3>暂无分发给你的试卷</h3>
        <p>教师发布考试后，试卷会出现在这里；也可以在工作台整理错题。</p>
        <button @click="router.push('/platform/campus/student/courses')">查看我的课程</button>
      </div>
      <div v-for="g in examGroups" :key="g.course.id" class="exam-group">
        <p class="muted group-title">{{ g.course.name }} · {{ g.course.term }}</p>
        <div class="exam-cards">
          <article v-for="e in g.exams" :key="e.id" class="exam-card">
            <div class="exam-card-head">
              <strong>{{ e.title }}</strong>
              <t-tag size="small" variant="light" :theme="stateTheme[e.state] || 'default'">{{ stateLabel[e.state] || e.state }}</t-tag>
            </div>
            <p class="muted">限时 {{ e.duration_minutes }} 分钟 · {{ fmt(e.opens_at) }} — {{ fmt(e.closes_at) }}</p>
            <p class="muted">{{ e.can_manage ? '' : (attemptLabel[e.attempt_state] || '未开始') }}</p>
            <div class="exam-card-actions">
              <button v-if="examAction(e) === 'start'" class="primary" :disabled="busy" @click="startExam(e)">开始考试</button>
              <button v-else-if="examAction(e) === 'continue'" class="primary" :disabled="busy" @click="router.push('/platform/campus/exams/' + e.id)">继续答题</button>
              <button v-else-if="examAction(e) === 'score'" :disabled="busy" @click="showScore(e)">查看成绩与解析</button>
              <span v-else class="muted">{{ e.state === 'closed' || e.state === 'grades_submitted' ? '等待教师评阅与教务发布' : '' }}</span>
            </div>
            <p v-if="scoreDetail && scoreDetail.examId === e.id" class="score-line">
              正式成绩：<strong>{{ scoreDetail.score ?? '—' }}</strong> 分
              <small v-if="scoreDetail.state">（{{ attemptLabel[scoreDetail.state] || scoreDetail.state }}）</small>
            </p>
          </article>
        </div>
      </div>
      <p class="muted">错题与薄弱知识点可在考试工作台的“我的错题”中查看。</p>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title"><div><h2>正式成绩</h2><p class="muted">由教师评阅、教务发布后显示</p></div></div>
      <div v-if="!gradesReady" class="not-ready"><span class="empty-mark">▥</span><div><h3>成绩模块后端部署中</h3><p>成绩接口尚未上线，发布后自动同步，无需手动刷新。</p></div></div>
      <div v-else-if="grades.length" class="campus-table-wrap">
        <table><thead><tr><th>课程</th><th>学期</th><th>类别</th><th>成绩</th><th>学分</th></tr></thead>
          <tbody><tr v-for="(g, i) in grades" :key="i">
            <td>{{ g.course_name || g.name || '—' }}</td>
            <td>{{ g.term || g.semester || '—' }}</td>
            <td>{{ g.kind || g.type || '课程总评' }}</td>
            <td><strong>{{ g.score ?? g.grade ?? g.final_score ?? '—' }}</strong></td>
            <td>{{ g.credit ?? '—' }}</td>
          </tr></tbody>
        </table>
      </div>
      <p v-else class="muted">暂无正式成绩。</p>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title"><div><h2>学分进度</h2><p class="muted">按培养方案累计</p></div></div>
      <div v-if="!creditsReady" class="not-ready"><span class="empty-mark">◔</span><div><h3>学分模块后端部署中</h3><p>学分接口尚未上线，上线后自动显示已修 / 要求学分与绩点。</p></div></div>
      <template v-else>
        <div class="credit-row">
          <t-progress :percentage="creditPercent" :label="`${earned} / ${required} 学分`" theme="circle" :color="{ from: '#ac272a', to: '#d8834a' }" />
          <div>
            <p><strong>已修学分 {{ earned }}</strong><span class="muted"> · 要求 {{ required }}</span></p>
            <p v-if="credits && credits.gpa !== undefined && credits.gpa !== null">平均绩点 GPA：<strong>{{ credits.gpa }}</strong></p>
          </div>
        </div>
        <p v-if="!required && !earned" class="muted">暂无学分数据。</p>
      </template>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.exam-group { margin: 18px 0; }
.group-title { margin: 6px 0 10px; font-size: 13px; }
.exam-cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 14px; }
.exam-card { border: 1px solid #e2e7ed; border-radius: 9px; padding: 16px 18px; background: #fdfbf9; }
.exam-card-head { display: flex; justify-content: space-between; align-items: center; gap: 10px; }
.exam-card-head strong { font-size: 15px; color: #21374e; }
.exam-card p { margin: 6px 0; font-size: 12px; }
.exam-card-actions { display: flex; gap: 10px; align-items: center; margin-top: 10px; }
.score-line { border-top: 1px dashed #e2e7ed; padding-top: 8px; color: #ac272a; }
.score-line strong { font-size: 16px; }
.credit-row { display: flex; align-items: center; gap: 26px; flex-wrap: wrap; }
.credit-row p { margin: 4px 0; }
.credit-row strong { color: #21374e; }
.not-ready { display: flex; gap: 16px; align-items: flex-start; padding: 18px; background: #faf6f2; border: 1px dashed #d8c6b8; border-radius: 9px; }
.not-ready h3 { margin: 0 0 4px; color: #8f2428; font-size: 15px; }
.not-ready p { margin: 0; color: #697b8e; font-size: 13px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
