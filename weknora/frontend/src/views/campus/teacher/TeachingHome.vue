<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { teacherAPI, isNotReady, normalizeSchedules, type CampusCourse, type Exam, type Attempt, type ScheduleSlot } from '@/api/campus/teacher'
import { campusAPI } from '@/api/campus'
import { MessagePlugin } from 'tdesign-vue-next'
import TeacherNav from '@/components/campus/TeacherNav.vue'
import ClassRoster from '@/components/campus/ClassRoster.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const courses = ref<CampusCourse[]>([])
const examsByCourse = ref<Record<string, Exam[]>>({})
const attemptsByExam = ref<Record<string, Attempt[]>>({})
const slots = ref<ScheduleSlot[]>([])
const scheduleReady = ref(true)
// 课程邀请(教师端入口):对任教课程生成专属邀请链接,明文一次展示
const inviteCourseId = ref('')
const inviteForm = ref({ valid_days: 7, max_uses: 40 })
const courseInvites = ref<any[]>([])
const inviteGenerating = ref(false)
const inviteDialog = ref(false)
const createdInvite = ref<{ token: string; join_path: string; expires_at: string } | null>(null)
// 授课班级名单与成绩
const rosterCourse = ref<CampusCourse | null>(null)
const rosterVisible = ref(false)
const taughtClasses = computed(() => {
  const seen = new Map<string, { id: string; name: string }>()
  for (const c of courses.value) {
    if (c.class_id && !seen.has(c.class_id)) seen.set(c.class_id, { id: c.class_id, name: c.class_name || '未命名班级' })
  }
  return [...seen.values()]
})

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

async function loadCourseInvites() {
  if (!inviteCourseId.value) { courseInvites.value = []; return }
  courseInvites.value = await campusAPI.invites(inviteCourseId.value)
}
async function generateCourseInvite() {
  if (!inviteCourseId.value) { MessagePlugin.warning('请先选择任教课程'); return }
  inviteGenerating.value = true
  try {
    createdInvite.value = await campusAPI.invite(inviteCourseId.value, { valid_days: inviteForm.value.valid_days, max_uses: inviteForm.value.max_uses })
    inviteDialog.value = true
    await loadCourseInvites()
    MessagePlugin.success('课程邀请链接已生成')
  } catch (e: any) { MessagePlugin.error(e?.response?.data?.message || e?.message || '生成失败') } finally { inviteGenerating.value = false }
}
async function copyText(text: string, ok: string) {
  if (!text) return
  try { await navigator.clipboard.writeText(text); MessagePlugin.success(ok) } catch {
    const ta = document.createElement('textarea'); ta.value = text; document.body.appendChild(ta); ta.select()
    try { document.execCommand('copy'); MessagePlugin.success(ok) } catch { MessagePlugin.error('复制失败，请手动选择复制') } finally { document.body.removeChild(ta) }
  }
}
const inviteFullLink = () => createdInvite.value ? location.origin + createdInvite.value.join_path : ''
const fmtInviteDate = (s: string) => new Date(s).toLocaleString('zh-CN', { hour12: false })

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
        <div><h2>课程邀请</h2><p class="muted">对任教课程生成专属邀请链接，已开通账号的学生凭码加入课程；链接明文只展示一次。</p></div>
      </div>
      <div class="invite-row">
        <label>任教课程<select v-model="inviteCourseId" :disabled="busy" @change="run(loadCourseInvites)"><option value="" disabled>选择课程</option><option v-for="c in courses" :key="c.id" :value="c.id">{{ c.name }} · {{ c.class_name || '课程空间' }}</option></select></label>
        <label>有效天数<select v-model="inviteForm.valid_days"><option v-for="d in [1,3,7,14,30]" :key="d" :value="d">{{ d }} 天</option></select></label>
        <label>人数上限<input v-model.number="inviteForm.max_uses" type="number" min="1" max="1000"></label>
        <button class="primary" :disabled="busy || inviteGenerating || !inviteCourseId" @click="generateCourseInvite">生成课程邀请链接</button>
      </div>
      <p v-if="!courses.length" class="muted">暂无任教课程。任教课程由教务分配，也可直接创建课程空间。</p>
      <div v-else-if="courseInvites.length" class="invite-list">
        <div v-for="i in courseInvites" :key="i.id" class="campus-row">
          <span>{{ i.email || '通用邀请' }} · 已使用 {{ i.uses }} / {{ i.max_uses }} · 有效期至 {{ fmtInviteDate(i.expires_at) }}</span>
          <span v-if="i.revoked">已撤销</span>
        </div>
      </div>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><h2>授课班级</h2><p class="muted">点击班级查看学生名单与已发布成绩。</p></div>
      </div>
      <div v-if="!taughtClasses.length" class="campus-empty">
        <span class="empty-mark">▦</span>
        <h3>暂无授课班级</h3>
        <p>任教课程绑定行政班后，这里即可查看班级名单与成绩。</p>
      </div>
      <div v-else class="campus-course-grid">
        <button v-for="c in taughtClasses" :key="c.id" class="campus-course-card" @click="rosterCourse = courses.find(x => x.class_id === c.id) || null; rosterVisible = true">
          <div class="course-card-top"><span class="course-monogram">{{ c.name.slice(0, 1) }}</span><t-tag size="small" variant="light" theme="primary">授课班级</t-tag></div>
          <h3>{{ c.name }}</h3>
          <p>名单与成绩</p>
          <footer><span>{{ courses.filter(x => x.class_id === c.id).length }} 门任教课程</span><span>查看班级</span></footer>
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

    <t-dialog v-model:visible="inviteDialog" header="课程邀请链接已生成" width="480px" :footer="false" :close-on-overlay-click="false">
      <p class="campus-alert error"><span>明文只展示这一次，关闭后无法再查看。请立即复制并交给学生。</span></p>
      <div class="invite-token"><p>{{ createdInvite?.token }}</p></div>
      <p class="muted">加入链接：{{ inviteFullLink() }}</p>
      <p class="muted">有效期至 {{ createdInvite ? fmtInviteDate(createdInvite.expires_at) : '—' }} · 人数上限 {{ inviteForm.max_uses }}</p>
      <div style="display:flex;gap:8px;justify-content:flex-end;margin-top:14px">
        <t-button variant="outline" theme="primary" @click="inviteDialog = false">关闭</t-button>
        <t-button variant="outline" @click="copyText(createdInvite?.token || '', '邀请码已复制')">复制邀请码</t-button>
        <t-button theme="primary" @click="copyText(inviteFullLink(), '邀请链接已复制')">复制邀请链接</t-button>
      </div>
    </t-dialog>

    <t-drawer v-model:visible="rosterVisible" header="班级详情" size="820px" :footer="false" destroy-on-close>
      <ClassRoster v-if="rosterCourse?.class_id" :class-id="rosterCourse.class_id" :class-name="rosterCourse.class_name || '班级'"/>
    </t-drawer>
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
.invite-row { display: flex; flex-wrap: wrap; gap: 14px; align-items: flex-end; }
.invite-row label { display: flex; flex-direction: column; gap: 6px; font-size: 13px; color: #697b8e; }
.invite-row input, .invite-row select { border: 1px solid #ccd7e2; border-radius: 6px; padding: 9px 11px; font: inherit; color: #26374a; min-width: 150px; background: #fff; }
.invite-row button { min-height: 40px; }
.invite-list { margin-top: 14px; }
.invite-token { margin: 12px 0; padding: 14px; border: 1px dashed #ccd7e2; border-radius: 6px; background: #f3f5f8; text-align: center; }
.invite-token p { margin: 0; font-family: ui-monospace, Menlo, Consolas, monospace; font-size: 18px; word-break: break-all; color: #21374e; user-select: all; }
.not-ready { display: flex; gap: 16px; align-items: flex-start; padding: 18px; background: #faf6f2; border: 1px dashed #d8c6b8; border-radius: 9px; }
.not-ready h3 { margin: 0 0 4px; color: #8f2428; font-size: 15px; }
.not-ready p { margin: 0; color: #697b8e; font-size: 13px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
