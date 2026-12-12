<script setup lang="ts">
import { ref, computed, watch, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { teacherAPI, isNotReady, type CampusCourse, type GradebookRow } from '@/api/campus/teacher'
import TeacherNav from '@/components/campus/TeacherNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const courses = ref<CampusCourse[]>([])
const courseId = ref('')
const rows = ref<GradebookRow[]>([])
const ready = ref(true)
const members = ref<any[]>([])

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const statusLabel = (s?: string) => ({ draft: '待提交', submitted: '待教务审核', approved: '已审核' }[s || ''] || s || '待提交')
const statusTheme = (s?: string) => ({ draft: 'default', submitted: 'warning', approved: 'success' }[s || ''] || 'default')
const course = computed(() => courses.value.find(c => c.id === courseId.value))
const submittedCount = computed(() => rows.value.filter(r => r.status === 'submitted' || r.status === 'approved').length)

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function loadCourses() {
  await campus.load()
  courses.value = await teacherAPI.courses()
  if (!courses.value.some(c => c.id === courseId.value)) courseId.value = courses.value[0]?.id || ''
  await loadGradebook()
}

async function loadGradebook() {
  rows.value = []; members.value = []; ready.value = true
  if (!courseId.value) return
  const r = await teacherAPI.gradebook(courseId.value)
  if (isNotReady(r)) {
    // 成绩册后端未就绪：回退展示学生名册，明确提示部署中
    ready.value = false
    try { members.value = await teacherAPI.members(courseId.value) } catch { members.value = [] }
    return
  }
  ready.value = true
  rows.value = r || []
}

async function submitGradebook() {
  await run(async () => {
    const r = await teacherAPI.submitGradebook(courseId.value)
    if (isNotReady(r)) {
      notice.value = '成绩册提交接口后端部署中，暂不可提交'
      return
    }
    notice.value = '成绩册已提交教务审核'
    await loadGradebook()
  })
}

function switchPortal(p: string) {
  campus.choose(p as any)
  const home = p === 'teacher' ? '/platform/campus/teacher' : p === 'academic' ? '/platform/campus' : '/platform/campus/student'
  router.push(home).catch(() => {})
}

watch(courseId, () => run(loadGradebook))
onMounted(() => run(loadCourses))
</script>

<template>
  <div class="campus-app">
    <header class="campus-top">
      <div>
        <p class="campus-date">湘潭理工学院 · KnowOrder 教学空间</p>
        <h1>成绩册</h1>
        <p>录入与核对课程成绩，提交后由教务审核发布。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <TeacherNav active="gradebook" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(loadCourses)">重试</button></div>
    <div v-if="notice" class="campus-alert" role="status">{{ notice }}</div>
    <p v-if="busy" class="campus-loading">正在处理…</p>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><span class="campus-eyebrow">GRADEBOOK</span><h2 style="margin-top:10px">课程成绩册</h2></div>
        <label>当前课程
          <select v-model="courseId" :disabled="busy" aria-label="成绩册课程">
            <option value="" disabled>选择任教课程</option>
            <option v-for="c in courses" :key="c.id" :value="c.id">{{ c.name }} · {{ c.class_name }}</option>
          </select>
        </label>
      </div>

      <div v-if="!courseId" class="campus-empty"><h3>先选择一门任教课程</h3><p>成绩册按课程维护。</p></div>

      <template v-else-if="!ready">
        <div class="not-ready"><span class="empty-mark">▥</span><div><h3>成绩册模块后端部署中</h3><p>成绩册接口尚未上线。学生名单已从课程成员接口读取，成绩列待后端部署后自动启用。</p></div></div>
        <div v-if="members.length" class="campus-table-wrap">
          <table><thead><tr><th>学号</th><th>姓名</th><th>状态</th></tr></thead>
            <tbody><tr v-for="m in members" :key="m.student_id || m.user_id || m.id">
              <td>{{ m.student_no || '—' }}</td>
              <td>{{ m.real_name || m.name || '—' }}</td>
              <td>{{ m.status || '—' }}</td>
            </tr></tbody>
          </table>
        </div>
        <p v-else class="muted">暂无学生名册。</p>
      </template>

      <template v-else>
        <div class="campus-section-title">
          <p class="muted">已提交 {{ submittedCount }} / {{ rows.length }} 人。提交后等待教务审核发布。</p>
          <button class="primary" :disabled="busy || !rows.length" @click="submitGradebook">提交成绩册至教务</button>
        </div>
        <div v-if="!rows.length" class="campus-empty">
          <span class="empty-mark">▥</span>
          <h3>暂无成绩数据</h3>
          <p>考试与平时成绩汇总后显示在这里。</p>
        </div>
        <div v-else class="campus-table-wrap">
          <table><thead><tr><th>学号</th><th>姓名</th><th>平时</th><th>期中</th><th>期末</th><th>总评</th><th>状态</th><th>更新时间</th></tr></thead>
            <tbody><tr v-for="(r, i) in rows" :key="r.student_id || i">
              <td>{{ r.student_no || '—' }}</td>
              <td>{{ r.real_name || r.name || '—' }}</td>
              <td>{{ r.regular ?? '—' }}</td>
              <td>{{ r.midterm ?? '—' }}</td>
              <td>{{ r.final ?? '—' }}</td>
              <td><strong>{{ r.total ?? r.score ?? '—' }}</strong></td>
              <td><t-tag size="small" variant="light" :theme="statusTheme(r.status)">{{ statusLabel(r.status) }}</t-tag></td>
              <td>{{ r.updated_at ? new Date(r.updated_at).toLocaleString() : '—' }}</td>
            </tr></tbody>
          </table>
        </div>
      </template>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.not-ready { display: flex; gap: 16px; align-items: flex-start; padding: 18px; background: #faf6f2; border: 1px dashed #d8c6b8; border-radius: 9px; margin-bottom: 18px; }
.not-ready h3 { margin: 0 0 4px; color: #8f2428; font-size: 15px; }
.not-ready p { margin: 0; color: #697b8e; font-size: 13px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
