<template>
  <div class="ko-page">
    <header class="ko-header">
      <div><h1>排课管理</h1><p>按班级、教师或课程查看课表;同教师/同教室/同班级同时段冲突会被拒绝。</p></div>
      <t-button theme="primary" @click="adding=!adding">{{ adding ? '收起' : '添加排课' }}</t-button>
    </header>

    <section class="ko-panel ko-filter">
      <label class="ko-filter-label">查看维度</label>
      <t-select v-model="filter.class_id" :options="classOptions" placeholder="全部班级" clearable filterable/>
      <t-select v-model="filter.teacher_id" :options="teacherOptions" placeholder="全部教师" clearable filterable/>
      <t-select v-model="filter.course_id" :options="courseOptions" placeholder="全部课程" clearable filterable/>
      <span class="ko-muted">{{ filtered.length }} 条排课</span>
    </section>

    <section v-if="adding" class="ko-panel">
      <h2 class="ko-panel-title">添加排课</h2>
      <div class="ko-grid">
        <t-select v-model="form.course_id" :options="courseOptions" placeholder="选择课程" filterable/>
        <t-select v-model="form.weekday" :options="weekdayOptions" placeholder="星期"/>
        <t-input-number v-model="form.period_start" :min="1" :max="12" placeholder="开始节次"/>
        <t-input-number v-model="form.period_count" :min="1" :max="4" placeholder="连堂节数"/>
        <t-input v-model="form.room" placeholder="教室(如 A201)" maxlength="50"/>
        <t-input v-model="form.week_pattern" placeholder="周次(如 1-16周)" maxlength="50"/>
        <t-button theme="primary" :loading="busy" @click="submit">保存排课</t-button>
      </div>
      <p v-if="formError" class="ko-error">{{ formError }}</p>
    </section>

    <section class="ko-panel">
      <h2 class="ko-panel-title">周课表</h2>
      <div v-if="filtered.length" class="timetable" :style="{ '--periods': '12' }">
        <div class="tt-corner">节次</div>
        <div v-for="d in 7" :key="d" class="tt-head">{{ weekdayNames[d] }}</div>
        <template v-for="p in 12" :key="'p'+p">
          <div class="tt-period">{{ p }}</div>
          <div v-for="d in 7" :key="d" class="tt-cell"/>
        </template>
        <div v-for="(s, i) in positioned" :key="s.id" class="tt-block"
             :style="{ gridColumn: s.weekday + 1, gridRow: s.start_section + 1 + ' / span ' + s.span }">
          <strong>{{ s.course_name }}</strong>
          <span>{{ s.teacher_name }} · {{ s.location }}</span>
          <small>{{ s.weeks }}</small>
        </div>
      </div>
      <div v-else class="ko-empty">当前维度暂无排课。点右上角「添加排课」安排第一节课。</div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { MessagePlugin } from 'tdesign-vue-next'
import { campusAPI } from '@/api/campus'
import { useCampusStore } from '@/stores/campus'

const campus = useCampusStore()

interface Slot {
  id: string
  course_id?: string
  course_name?: string
  teacher_id?: string
  teacher_name?: string
  class_name?: string
  weekday: number
  start_section: number
  end_section: number
  location?: string
  weeks?: string
  remark?: string
}

const slots = ref<Slot[]>([])
const courses = ref<any[]>([])
const classes = ref<any[]>([])
const teachers = ref<any[]>([])
const busy = ref(false)
const adding = ref(false)
const formError = ref('')
const filter = ref<{ class_id: string; teacher_id: string; course_id: string }>({ class_id: '', teacher_id: '', course_id: '' })
const form = ref({ course_id: '', weekday: 1, period_start: 1, period_count: 2, room: '', week_pattern: '1-16周' })

const weekdayOptions = [1,2,3,4,5,6,7].map(d => ({ label: '周' + '一二三四五六日'[d-1], value: d }))
const weekdayNames: Record<number, string> = { 1:'周一',2:'周二',3:'周三',4:'周四',5:'周五',6:'周六',7:'周日' }
const courseOptions = computed(() => courses.value.map((c:any) => ({ label: `${c.name} · ${c.code}`, value: c.id })))
const classOptions = computed(() => classes.value.map((c:any) => ({ label: c.name, value: c.id })))
const teacherOptions = computed(() => teachers.value.map((t:any) => ({ label: `${t.name} · ${t.teacher_no || t.email}`, value: t.user_id })))

const filtered = computed(() => slots.value.filter(s =>
  (!filter.value.class_id || s.class_id === filter.value.class_id) &&
  (!filter.value.teacher_id || s.teacher_id === filter.value.teacher_id) &&
  (!filter.value.course_id || s.course_id === filter.value.course_id)))

const positioned = computed(() => filtered.value
  .filter(s => s.weekday >= 1 && s.weekday <= 7 && s.start_section >= 1 && s.start_section <= 12)
  .map(s => ({ ...s, span: Math.max(1, Math.min((s.end_section || s.start_section) - s.start_section + 1, 12 - s.start_section + 1)) })))

async function load() {
  busy.value = true
  try {
    const [s, cs, cl, ro] = await Promise.all([
      campusAPI.schedules(),
      campusAPI.courses(),
      campusAPI.classes(campus.schoolId || ''),
      campusAPI.roles(campus.schoolId || ''),
    ])
    slots.value = Array.isArray(s) ? s : []
    courses.value = Array.isArray(cs) ? cs : []
    classes.value = Array.isArray(cl) ? cl : []
    teachers.value = Array.isArray(ro) ? ro.filter((r:any) => r.role === 'teacher') : []
  } finally { busy.value = false }
}
async function submit() {
  formError.value = ''
  const f = form.value
  if (!f.course_id || !f.room.trim() || !f.week_pattern.trim()) { formError.value = '请填写课程、教室和周次'; return }
  busy.value = true
  try {
    await campusAPI.createSchedule(f.course_id, { weekday: f.weekday, period_start: f.period_start, period_count: f.period_count, room: f.room.trim(), week_pattern: f.week_pattern.trim() })
    MessagePlugin.success('排课已保存')
    adding.value = false
    await load()
  } catch (e: any) {
    formError.value = e?.response?.data?.message || e?.message || '排课保存失败(可能存在时间冲突)'
  } finally { busy.value = false }
}
onMounted(load)
</script>
<style scoped>
.ko-page { max-width: 1180px; margin: 0 auto; padding: 28px 32px 60px; }
.ko-header { display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 20px; }
.ko-header h1 { font-size: 24px; color: var(--ko-text-primary, #21374E); margin: 0 0 6px; }
.ko-header p { color: var(--ko-navy-6, #5F7187); margin: 0; font-size: 13px; }
.ko-panel { background: #fff; border-radius: 8px; padding: 20px; margin-bottom: 16px; box-shadow: 0 1px 3px rgba(33,55,78,.06); }
.ko-panel-title { font-size: 15px; margin: 0 0 14px; color: var(--ko-text-primary, #21374E); }
.ko-filter { display: flex; gap: 10px; align-items: center; flex-wrap: wrap; }
.ko-filter-label { color: var(--ko-navy-6, #5F7187); font-size: 13px; }
.ko-filter .t-select { min-width: 170px; }
.ko-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(140px, 1fr)); gap: 10px; align-items: center; }
.ko-muted { color: var(--ko-navy-6, #5F7187); font-size: 12px; }
.ko-error { color: var(--ko-red-7, #AC272A); font-size: 13px; margin: 10px 0 0; }
.ko-empty { color: var(--ko-navy-6, #5F7187); padding: 24px; text-align: center; font-size: 13px; }

/* 周课表网格:首行表头(节次+7天),随后 12 节 */
.timetable {
  display: grid;
  grid-template-columns: 52px repeat(7, 1fr);
  grid-template-rows: 36px repeat(12, minmax(52px, auto));
  gap: 1px;
  background: #e7ecf2;
  border: 1px solid #dde4ec;
  border-radius: 8px;
  overflow: hidden;
}
.tt-corner, .tt-head, .tt-period, .tt-cell { background: #fff; }
.tt-head { background: #f3f5f8; display: flex; align-items: center; justify-content: center; font-size: 13px; color: var(--ko-text-primary, #21374E); font-weight: 600; }
.tt-period { display: flex; align-items: center; justify-content: center; font-size: 11px; color: var(--ko-navy-6, #5F7187); }
.tt-cell { min-height: 52px; }
.tt-block {
  background: #eef2f7; border-left: 3px solid var(--ko-red-7, #AC272A); border-radius: 6px;
  margin: 2px; padding: 6px 8px; display: flex; flex-direction: column; gap: 2px; overflow: hidden;
}
.tt-block strong { font-size: 12px; color: var(--ko-text-primary, #21374E); }
.tt-block span { font-size: 11px; color: var(--ko-navy-6, #5F7187); }
.tt-block small { font-size: 10px; color: var(--ko-navy-5, #91A4B9); }
</style>
