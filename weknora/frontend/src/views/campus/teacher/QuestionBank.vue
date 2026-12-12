<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { teacherAPI, type CampusCourse, type Exam, type Attempt } from '@/api/campus/teacher'
import TeacherNav from '@/components/campus/TeacherNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const courses = ref<CampusCourse[]>([])
const courseId = ref('')
const exams = ref<Exam[]>([])
const current = ref<Exam | null>(null)
const attempts = ref<Attempt[]>([])
const reviewed = ref(false)
const confirmPublish = ref(false)
const confirmClose = ref(false)
const review = ref<Attempt | null>(null)
const marks = ref<Record<string, number>>({})
const feedback = ref('')

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const stateLabel: Record<string, string> = { draft: '草稿', published: '已分发', closed: '待阅卷', grades_submitted: '待教务发布', released: '成绩已发布' }
const stateTheme: Record<string, string> = { draft: 'default', published: 'primary', closed: 'warning', grades_submitted: 'warning', released: 'success' }
const attemptLabel: Record<string, string> = { assigned: '待开始', started: '作答中', submitted: '已交卷', graded: '已评阅', absent: '缺考' }

const pendingCount = computed(() => attempts.value.filter(a => a.state === 'submitted').length)
const shortQuestions = computed(() => (current.value?.questions || []).filter(q => q.kind === 'short'))

function fmt(s: string) { const d = new Date(s); return isNaN(d.getTime()) ? s : d.toLocaleString() }
function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function loadCourses() {
  await campus.load()
  courses.value = await teacherAPI.courses()
  if (!courses.value.some(c => c.id === courseId.value)) {
    courseId.value = courses.value[0]?.id || ''
  }
  await loadExams()
}

async function loadExams() {
  current.value = null; attempts.value = []; review.value = null
  confirmPublish.value = false; confirmClose.value = false; reviewed.value = false
  exams.value = courseId.value ? await teacherAPI.courseExams(courseId.value) : []
}

async function open(e: Exam) {
  await run(async () => {
    const d = await teacherAPI.examDetail(e.id)
    current.value = d.exam
    reviewed.value = false
    confirmPublish.value = false
    confirmClose.value = false
    review.value = null
    attempts.value = current.value.state !== 'draft' ? await teacherAPI.examAttempts(e.id) : []
  })
}

async function action(name: string) {
  await run(async () => {
    await teacherAPI.examAction(current.value!.id, name, reviewed.value)
    // 不调用 open()：run() 有 busy 守卫，嵌套调用会被跳过
    const d = await teacherAPI.examDetail(current.value!.id)
    current.value = d.exam
    reviewed.value = false
    confirmPublish.value = false
    confirmClose.value = false
    review.value = null
    attempts.value = current.value.state !== 'draft' ? await teacherAPI.examAttempts(current.value!.id) : []
    notice.value = name === 'publish' ? '试卷已分发，题目与学生名单已锁定'
      : name === 'close' ? '考试已结束，未交答卷已按最后保存内容收卷'
      : name === 'submit-grades' ? '成绩已提交教务审核'
      : '成绩已正式发布，学生可查看答案与错题'
  })
}

function openReview(a: Attempt) {
  review.value = a
  marks.value = {}
  for (const q of shortQuestions.value) marks.value[q.id] = a.marks?.[q.id] || 0
  feedback.value = a.feedback || ''
}

async function grade() {
  await run(async () => {
    await teacherAPI.gradeAttempt(current.value!.id, review.value!.student_id, marks.value, feedback.value)
    attempts.value = await teacherAPI.examAttempts(current.value!.id)
    review.value = null
    notice.value = '评阅已保存，成绩尚未对学生发布'
  })
}

function switchPortal(p: string) {
  campus.choose(p as any)
  const home = p === 'teacher' ? '/platform/campus/teacher' : p === 'academic' ? '/platform/campus' : '/platform/campus/student'
  router.push(home).catch(() => {})
}

watch(courseId, () => run(loadExams))
onMounted(() => run(loadCourses))
</script>

<template>
  <div class="campus-app">
    <header class="campus-top">
      <div>
        <p class="campus-date">湘潭理工学院 · KnowOrder 教学空间</p>
        <h1>题库与考试</h1>
        <p>创建试卷、分发考试、评阅答卷并提交成绩。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <TeacherNav active="exams" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(loadCourses)">重试</button></div>
    <div v-if="notice" class="campus-alert" role="status">{{ notice }}</div>
    <p v-if="busy" class="campus-loading">正在处理…</p>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><span class="campus-eyebrow">ASSESSMENT & FEEDBACK</span><h2 style="margin-top:10px">试卷与考试</h2></div>
        <label>当前课程
          <select v-model="courseId" :disabled="busy" aria-label="考试课程">
            <option value="" disabled>选择任教课程</option>
            <option v-for="c in courses" :key="c.id" :value="c.id">{{ c.name }} · {{ c.class_name }}</option>
          </select>
        </label>
      </div>
      <p class="muted">单选、多选自动判分，简答题由教师评阅；教师提交成绩后，由教务审核发布正式成绩。</p>
      <div class="toolbar">
        <button class="primary" :disabled="busy || !courseId" @click="router.push('/platform/campus/exams')">新建 / 编辑试卷</button>
        <button :disabled="busy" @click="run(loadExams)">刷新列表</button>
      </div>

      <div v-if="!courseId" class="campus-empty"><h3>先选择一门任教课程</h3><p>试卷与考试均挂在课程下。</p></div>
      <div v-else-if="!exams.length" class="campus-empty">
        <span class="empty-mark">▣</span>
        <h3>这门课还没有试卷</h3>
        <p>在考试工作台新建试卷：支持手工录题、AI 辅助出题与 JSON 导入。</p>
        <button class="primary" @click="router.push('/platform/campus/exams')">去新建试卷</button>
      </div>
      <div v-else class="exam-list">
        <button v-for="e in exams" :key="e.id" :class="{ selected: current?.id === e.id }" @click="open(e)">
          <span class="exam-head">
            <strong>{{ e.title }}</strong>
            <t-tag size="small" variant="light" :theme="stateTheme[e.state] || 'default'">{{ stateLabel[e.state] || e.state }}</t-tag>
          </span>
          <small>{{ e.duration_minutes }} 分钟 · {{ fmt(e.opens_at) }} — {{ fmt(e.closes_at) }}</small>
          <small>分发 {{ e.participant_count }} 人</small>
        </button>
      </div>
    </section>

    <section v-if="current" class="campus-panel">
      <div class="campus-section-title"><h2>{{ current.title }}</h2><t-tag variant="light" :theme="stateTheme[current.state] || 'default'">{{ stateLabel[current.state] || current.state }}</t-tag></div>

      <div class="toolbar">
        <template v-if="current.state === 'draft'">
          <button :disabled="busy" @click="router.push('/platform/campus/exams')">编辑草稿</button>
          <label class="campus-check"><input v-model="reviewed" type="checkbox" :disabled="busy">已核验全部题目、答案与分值</label>
          <button class="primary" :disabled="busy || !reviewed" @click="confirmPublish = true">锁定并分发试卷</button>
        </template>
        <template v-if="current.state === 'published'">
          <button :disabled="busy" @click="confirmClose = !confirmClose">结束考试并收卷</button>
        </template>
        <button v-if="current.state === 'closed'" :disabled="busy" @click="action('submit-grades')">提交成绩至教务</button>
        <button v-if="current.state === 'grades_submitted' && current.can_release" class="primary" :disabled="busy" @click="action('release')">审核并发布成绩</button>
      </div>

      <div v-if="confirmPublish" class="campus-alert">发布后不能改题，学生不会提前看到答案。<button class="primary" :disabled="busy" @click="action('publish')">确认发布</button><button :disabled="busy" @click="confirmPublish = false">取消</button></div>
      <div v-if="confirmClose" class="campus-alert error">此操作会立即锁定全班答卷，未交卷按最后保存内容收卷。<button class="primary" :disabled="busy" @click="action('close')">确认结束考试</button><button :disabled="busy" @click="confirmClose = false">取消</button></div>

      <div v-if="current.state !== 'draft'" class="campus-section-title">
        <h3>答卷与评阅</h3>
        <span v-if="pendingCount" class="pending-badge">{{ pendingCount }} 份待评阅</span>
      </div>
      <div v-if="current.state !== 'draft'" class="campus-table-wrap">
        <table><thead><tr><th>姓名 / 学号</th><th>答卷状态</th><th>当前得分</th><th>操作</th></tr></thead>
          <tbody><tr v-for="a in attempts" :key="a.student_id">
            <td>{{ a.name }} / {{ a.student_no }}</td>
            <td>{{ attemptLabel[a.state] || a.state }}</td>
            <td>{{ a.score ?? '—' }}</td>
            <td><button :disabled="busy" v-if="['submitted', 'graded'].includes(a.state)" @click="openReview(a)">{{ current.state === 'closed' ? '评阅答卷' : '查看答卷' }}</button></td>
          </tr></tbody>
        </table>
        <p v-if="!attempts.length" class="muted">暂无学生答卷。</p>
      </div>

      <section v-if="review" class="review-panel">
        <h3>{{ review.name }} · 答卷评阅</h3>
        <article v-for="q in current.questions" :key="q.id" class="review-q">
          <p><strong>{{ q.prompt }}</strong>（{{ q.points }} 分）</p>
          <p class="answer">学生作答：{{ review.answers[q.id] || '未作答' }}</p>
          <p class="muted">参考答案：{{ q.answer }}</p>
          <label v-if="q.kind === 'short' && current.state === 'closed'">本题得分 / {{ q.points }}
            <input v-model.number="marks[q.id]" type="number" min="0" :max="q.points" :disabled="busy">
          </label>
          <p v-else>得分：{{ review.marks?.[q.id] || 0 }} / {{ q.points }}</p>
        </article>
        <label class="feedback">评语<textarea v-model="feedback" rows="3" :readonly="current.state !== 'closed'"></textarea></label>
        <div class="toolbar">
          <button v-if="current.state === 'closed'" class="primary" :disabled="busy" @click="grade">保存评阅结果</button>
          <button :disabled="busy" @click="review = null">关闭</button>
        </div>
      </section>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.toolbar { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; margin: 14px 0; }
.exam-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 14px; }
.exam-list > button { text-align: left; padding: 16px 18px; display: flex; flex-direction: column; gap: 8px; }
.exam-list .selected { border-color: #ac272a; background: #fff9f6; }
.exam-head { display: flex; justify-content: space-between; gap: 8px; align-items: center; }
.exam-list strong { font-size: 15px; color: #21374e; }
.exam-list small { font-size: 12px; color: #697b8e; }
.pending-badge { color: #ac272a; font-size: 13px; font-weight: 600; }
.review-panel { margin-top: 20px; padding-top: 16px; border-top: 1px solid #e2e7ed; }
.review-q { border: 1px solid #e9dfd8; background: #fdfbf9; padding: 16px; border-radius: 8px; margin: 12px 0; }
.review-q p { margin: 6px 0; font-size: 13px; }
.review-q .answer { padding: 10px; background: #fff; border-left: 3px solid #ba7966; }
.review-q input { width: 110px; }
.feedback { display: block; margin: 10px 0; }
.feedback textarea { width: 100%; font: inherit; font-size: 13px; border: 1px solid #ded5d1; border-radius: 6px; padding: 12px; resize: vertical; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
