<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { studentAPI, normalizeSchedules, isNotReady, type CampusCourse, type ScheduleSlot } from '@/api/campus/student'
import StudentNav from '@/components/campus/StudentNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const courses = ref<CampusCourse[]>([])
const slots = ref<ScheduleSlot[]>([])
const ready = ref(true)

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const weekdays = ['周一', '周二', '周三', '周四', '周五', '周六', '周日']
const palette = ['#ac272a', '#3a6ea5', '#4c7a4c', '#9c6b30', '#6b4f9e', '#2f7f77', '#a05a4a', '#55708c']

const maxSection = computed(() => Math.max(6, ...slots.value.map(s => s.end_section)))
const sectionRows = computed(() => Array.from({ length: maxSection.value }, (_, i) => i + 1))

function colorOf(s: ScheduleSlot) {
  let h = 0
  for (const ch of String(s.course_id || s.course_name || s.name || '')) h = (h * 31 + ch.charCodeAt(0)) >>> 0
  return palette[h % palette.length]
}
/** 第 w 天第 sec 节开始上课的课格 */
function startingSlots(w: number, sec: number) {
  return slots.value.filter(s => s.weekday === w && s.start_section === sec)
}
/** 第 w 天第 sec 节是否被任何课格覆盖 */
function coveredAt(w: number, sec: number) {
  return slots.value.some(s => s.weekday === w && s.start_section <= sec && s.end_section >= sec)
}
function spanOf(s: ScheduleSlot) { return Math.max(1, s.end_section - s.start_section + 1) }

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function load() {
  await campus.load()
  courses.value = await studentAPI.courses()
  // 优先聚合接口 /me/schedules；未就绪则逐课程拉取 /courses/{id}/schedules 兜底
  const agg = await studentAPI.schedules()
  if (!isNotReady(agg)) {
    ready.value = true
    slots.value = normalizeSchedules(agg)
    return
  }
  const actives = courses.value.filter(c => c.enrollment_status === 'active')
  const results = await Promise.all(actives.map(async c => {
    const r = await studentAPI.courseSchedules(c.id)
    return isNotReady(r) ? null : normalizeSchedules(r)
  }))
  const merged = results.filter(Boolean).flat() as ScheduleSlot[]
  if (merged.length) { ready.value = true; slots.value = merged } else { ready.value = false; slots.value = [] }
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
        <h1>我的课表</h1>
        <p>按星期与节次排布，数据来自排课模块。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <StudentNav active="timetable" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(load)">重试</button></div>
    <p v-if="busy" class="campus-loading">正在加载…</p>

    <section v-if="!ready && !busy" class="campus-panel">
      <div class="campus-empty">
        <span class="empty-mark">▦</span>
        <h3>课表模块后端部署中</h3>
        <p>排课与课表接口尚未上线。部署完成后，你的课表将按星期与节次自动显示在这里，无需重新登录。</p>
        <div class="empty-actions">
          <button class="primary" @click="router.push('/platform/campus/student/courses')">返回我的课程</button>
          <button @click="run(load)">重新检查</button>
        </div>
      </div>
    </section>

    <template v-else-if="ready">
      <div class="timetable-wrap">
        <table class="timetable">
          <thead>
            <tr><th class="sec-col">节次</th><th v-for="(w, i) in weekdays" :key="w">{{ w }}</th></tr>
          </thead>
          <tbody>
            <tr v-for="sec in sectionRows" :key="sec">
              <td class="sec-col">{{ sec }}</td>
              <template v-for="(w, wi) in weekdays" :key="w">
                <td v-for="s in startingSlots(wi + 1, sec)" :key="(s.id || '') + wi + sec + (s.course_name || '')" :rowspan="spanOf(s)" class="slot-cell">
                  <div class="slot" :style="{ background: colorOf(s) + '14', borderLeftColor: colorOf(s) }">
                    <strong>{{ s.course_name || s.name || '课程' }}</strong>
                    <span>{{ s.location || '' }}</span>
                    <small v-if="s.weeks">{{ s.weeks }}</small>
                    <small v-if="s.teacher_name">{{ s.teacher_name }}</small>
                  </div>
                </td>
                <td v-if="!coveredAt(wi + 1, sec)"></td>
              </template>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-if="!slots.length" class="muted">暂无排课数据。</p>
      <section class="campus-panel">
        <div class="campus-section-title"><h2>课程图例</h2></div>
        <ul class="legend">
          <li v-for="(name, i) in [...new Set(slots.map(s => s.course_name || s.name))]" :key="i">
            <span class="chip" :style="{ background: colorOf(slots.find(s => (s.course_name || s.name) === name) || slots[0]) }"></span>{{ name }}
          </li>
        </ul>
        <p v-if="!slots.length" class="muted">课表尚未排入课程。</p>
      </section>
    </template>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.timetable-wrap { overflow-x: auto; background: #fff; border: 1px solid #e2e7ed; border-radius: 9px; margin-bottom: 20px; }
.timetable { border-collapse: collapse; width: 100%; min-width: 760px; table-layout: fixed; }
.timetable th, .timetable td { border: 1px solid #eef1f5; padding: 0; vertical-align: top; text-align: center; }
.timetable thead th { padding: 10px 6px; font-size: 13px; color: #697b8e; background: #fafbfc; }
.timetable .sec-col { width: 56px; color: #697b8e; font-size: 12px; padding: 8px 0; }
.slot { margin: 2px; padding: 8px 6px; border-left: 3px solid; border-radius: 6px; min-height: 74px; display: flex; flex-direction: column; gap: 2px; }
.slot strong { font-size: 13px; color: #21374e; }
.slot span, .slot small { font-size: 11px; color: #697b8e; }
.legend { list-style: none; display: flex; flex-wrap: wrap; gap: 16px; margin: 0; padding: 0; }
.legend li { display: flex; align-items: center; gap: 8px; font-size: 13px; color: #32465c; }
.chip { width: 12px; height: 12px; border-radius: 3px; display: inline-block; }
.empty-mark { font-size: 26px; color: #ac272a; }
.empty-actions { display: flex; gap: 12px; justify-content: center; margin-top: 14px; }
</style>
