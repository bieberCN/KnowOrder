<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { studentAPI, type CampusCourse } from '@/api/campus/student'
import StudentNav from '@/components/campus/StudentNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const courses = ref<CampusCourse[]>([])
const search = ref('')

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const enrollmentLabel = (s: string) => ({ pending: '待审核', active: '已加入', rejected: '未通过', revoked: '已移出' }[s] || '课程')
const statusTheme = (s: string) => (s === 'active' ? 'success' : s === 'pending' ? 'warning' : 'danger')

const visible = computed(() =>
  courses.value.filter(c => (c.name + ' ' + c.code + ' ' + c.teacher_name).toLowerCase().includes(search.value.toLowerCase()))
)

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function load() {
  await campus.load()
  courses.value = await studentAPI.courses()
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
        <h1>我的课程</h1>
        <p>已选修的课程与课程空间，资料与考试均以课程为单位。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <StudentNav active="courses" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(load)">重试</button></div>
    <p v-if="busy" class="campus-loading">正在加载…</p>

    <label class="campus-course-search">搜索课程<input v-model="search" type="search" placeholder="课程名称、代码或教师"></label>

    <div v-if="busy" class="campus-empty">正在加载课程…</div>
    <div v-else-if="!courses.length" class="campus-empty">
      <span class="empty-mark">▤</span>
      <h3>还没有加入任何课程</h3>
      <p>使用教师提供的邀请码加入课程，资料与考试将在加入后开放。</p>
      <button class="primary" @click="router.push('/platform/campus/join')">使用邀请码加入课程</button>
    </div>
    <div v-else-if="!visible.length" class="campus-empty">没有匹配“{{ search }}”的课程，换一个关键词试试。</div>
    <div v-else class="campus-course-grid">
      <article v-for="c in visible" :key="c.id" class="campus-course-card my-course-card">
        <div class="course-card-top"><span class="course-monogram">{{ c.name.slice(0, 1) }}</span><t-tag size="small" variant="light" :theme="statusTheme(c.enrollment_status)">{{ enrollmentLabel(c.enrollment_status) }}</t-tag></div>
        <h3>{{ c.name }}</h3>
        <p>{{ c.code }} · {{ c.term }}</p>
        <p class="muted">{{ c.teacher_name || '授课教师待确认' }} · {{ c.class_name || '课程空间' }}</p>
        <div class="card-actions">
          <button class="primary" @click="router.push('/platform/campus/courses/' + c.id)">进入课程</button>
          <button :disabled="c.enrollment_status !== 'active'" @click="router.push('/platform/campus/exams')">考试与成绩</button>
        </div>
        <p v-if="c.enrollment_status !== 'active'" class="muted small">课程资料仅向已通过审核的在读成员开放。</p>
      </article>
    </div>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.my-course-card { display: flex; flex-direction: column; }
.card-actions { display: flex; gap: 10px; margin-top: 8px; }
.small { font-size: 12px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
