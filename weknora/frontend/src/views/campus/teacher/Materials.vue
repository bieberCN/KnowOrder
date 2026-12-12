<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { teacherAPI, type CampusCourse, type CampusLibrary, type CampusFile } from '@/api/campus/teacher'
import TeacherNav from '@/components/campus/TeacherNav.vue'

const campus = useCampusStore()
const route = useRoute()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const courses = ref<CampusCourse[]>([])
const courseId = ref('')
const libraries = ref<CampusLibrary[]>([])
const library = ref<CampusLibrary | null>(null)
const files = ref<CampusFile[]>([])
const newLibrary = ref('')

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function loadCourses() {
  await campus.load()
  courses.value = await teacherAPI.courses()
  const fromQuery = typeof route.query.course === 'string' ? route.query.course : ''
  if (!courses.value.some(c => c.id === courseId.value)) {
    courseId.value = courses.value.some(c => c.id === fromQuery) ? fromQuery : (courses.value[0]?.id || '')
  }
  await loadLibraries()
}

async function loadLibraries() {
  library.value = null; files.value = []
  if (!courseId.value) { libraries.value = []; return }
  libraries.value = await teacherAPI.libraries(courseId.value)
  if (libraries.value.length) await openLibrary(libraries.value[0])
}

async function openLibrary(l: CampusLibrary) {
  const d = await teacherAPI.libraryFiles(l.id)
  library.value = d.library
  files.value = d.files
}

async function createLibrary() {
  await run(async () => {
    const l = await teacherAPI.createLibrary({ name: newLibrary.value, scope: 'course', course_id: courseId.value })
    newLibrary.value = ''
    libraries.value = await teacherAPI.libraries(courseId.value)
    await openLibrary(l)
    notice.value = '课程知识库已创建'
  })
}

async function upload(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !library.value) return
  await run(async () => {
    await teacherAPI.upload(library.value!.id, file)
    await openLibrary(library.value!)
    notice.value = '文件已上传至课程空间库，学生共享已实时同步'
  })
  input.value = ''
}

async function togglePublish(f: CampusFile) {
  await run(async () => {
    await teacherAPI.publishFile(f.id, !f.published)
    await openLibrary(library.value!)
    notice.value = f.published ? '已撤回发布，校园端资料列表学生不可见（共享知识库仍实时同步）' : '已发布，校园端资料列表学生可见'
  })
}

async function download(f: CampusFile) {
  await run(async () => {
    const blob = await teacherAPI.download(f.id)
    const url = URL.createObjectURL(blob instanceof Blob ? blob : new Blob([blob]))
    const a = document.createElement('a')
    a.href = url; a.download = f.name; a.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  })
}

function switchPortal(p: string) {
  campus.choose(p as any)
  const home = p === 'teacher' ? '/platform/campus/teacher' : p === 'academic' ? '/platform/campus' : '/platform/campus/student'
  router.push(home).catch(() => {})
}

watch(courseId, () => run(loadLibraries))
onMounted(() => run(loadCourses))
</script>

<template>
  <div class="campus-app">
    <header class="campus-top">
      <div>
        <p class="campus-date">湘潭理工学院 · KnowOrder 教学空间</p>
        <h1>备课与资料</h1>
        <p>整理课程知识库，草稿自检后发布给学生。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <TeacherNav active="materials" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(loadCourses)">重试</button></div>
    <div v-if="notice" class="campus-alert" role="status">{{ notice }}</div>
    <p v-if="busy" class="campus-loading">正在处理…</p>

    <section class="campus-panel">
      <div class="campus-section-title">
        <div><span class="campus-eyebrow">COURSE MATERIALS</span><h2 style="margin-top:10px">课程知识库</h2></div>
        <label>当前课程
          <select v-model="courseId" :disabled="busy" aria-label="备课课程">
            <option value="" disabled>选择任教课程</option>
            <option v-for="c in courses" :key="c.id" :value="c.id">{{ c.name }} · {{ c.class_name }}</option>
          </select>
        </label>
      </div>
      <p class="muted">单文件最大 50 MB。上传后直接进入课程空间库，学生共享实时同步；「发布」控制校园端资料列表的可见性。</p>

      <div v-if="!courseId" class="campus-empty">
        <span class="empty-mark">▤</span>
        <h3>先选择一门任教课程</h3>
        <p>课程资料按课程整理，选课后再新建知识库。</p>
        <button @click="router.push('/platform/campus/courses')">前往课程空间</button>
      </div>
      <template v-else>
        <form class="campus-inline" @submit.prevent="createLibrary">
          <input v-model="newLibrary" placeholder="知识库名称，例如：教学设计与课件" required maxlength="100" :disabled="busy">
          <button class="primary" :disabled="busy">新建知识库</button>
        </form>
        <div class="campus-library-tabs">
          <button v-for="l in libraries" :key="l.id" :class="{ selected: library?.id === l.id }" @click="run(() => openLibrary(l))">▤ {{ l.name }}</button>
        </div>
        <p v-if="!libraries.length" class="muted">暂无知识库。新建一个，开始上传课件与讲义。</p>

        <template v-if="library">
          <div class="campus-section-title">
            <h3>{{ library.name }}</h3>
            <label class="campus-upload">上传文件<input type="file" accept=".pdf,.doc,.docx,.ppt,.pptx,.md,.txt,.csv" :disabled="busy" @change="upload"></label>
          </div>
          <div v-if="!files.length" class="campus-empty">
            <span class="empty-mark">▧</span>
            <h3>知识库还是空的</h3>
            <p>上传课件、讲义或练习，发布后学生即可查看。</p>
          </div>
          <div v-for="f in files" :key="f.id" class="campus-row">
            <div>
              <strong>{{ f.name }}</strong>
              <small>{{ (f.size / 1024).toFixed(1) }} KB · {{ f.published ? '已发布' : '私有 / 草稿' }}</small>
            </div>
            <div class="row-actions">
              <t-tag size="small" variant="light" :theme="f.published ? 'success' : 'default'">{{ f.published ? '学生可见' : '草稿' }}</t-tag>
              <button :disabled="busy" @click="download(f)">下载</button>
              <button class="primary" :disabled="busy" @click="togglePublish(f)">{{ f.published ? '撤回发布' : '发布给学生' }}</button>
            </div>
          </div>
        </template>
      </template>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.row-actions { display: flex; align-items: center; gap: 10px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
