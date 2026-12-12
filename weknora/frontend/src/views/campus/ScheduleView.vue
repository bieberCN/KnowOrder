<template>
  <div class="schedule-page" :aria-busy="busy">
    <header class="schedule-header">
      <div><span class="page-eyebrow">教学组织 / SCHEDULE</span><h1>排课管理</h1><p>统筹课程时间，让每一堂课各就其位。</p></div>
      <t-button theme="primary" size="large" @click="adding=!adding" :aria-expanded="adding"><template #icon><t-icon :name="adding ? 'chevron-up' : 'add'" /></template>{{ adding ? '收起表单' : '添加排课' }}</t-button>
    </header>

    <section class="schedule-summary" aria-label="当前筛选统计">
      <div><span class="summary-icon"><t-icon name="calendar" /></span><div><span>课程安排</span><strong>{{ filtered.length }}<small>条</small></strong></div></div>
      <div><span class="summary-icon"><t-icon name="book" /></span><div><span>开课课程</span><strong>{{ courseCount }}<small>门</small></strong></div></div>
      <div><span class="summary-icon"><t-icon name="location" /></span><div><span>使用教室</span><strong>{{ roomCount }}<small>间</small></strong></div></div>
      <div><span class="summary-icon"><t-icon name="time" /></span><div><span>上课日</span><strong>{{ activeDays }}<small>天 / 周</small></strong></div></div>
    </section>

    <section class="schedule-panel filter-panel" aria-label="筛选课表">
      <div class="filter-intro"><t-icon name="filter" /><strong>筛选课表</strong><span>按教学安排查找</span></div>
      <div class="filter-fields">
        <div class="field"><label for="schedule-class">班级</label><t-select input-id="schedule-class" v-model="filter.class_id" :options="classOptions" placeholder="全部班级" clearable filterable aria-label="筛选班级"/></div>
        <div class="field"><label for="schedule-teacher">授课教师</label><t-select input-id="schedule-teacher" v-model="filter.teacher_id" :options="teacherOptions" placeholder="全部教师" clearable filterable aria-label="筛选教师"/></div>
        <div class="field"><label for="schedule-course">课程</label><t-select input-id="schedule-course" v-model="filter.course_id" :options="courseOptions" placeholder="全部课程" clearable filterable aria-label="筛选课程"/></div>
        <t-button variant="text" theme="default" :disabled="!hasFilters" @click="resetFilters">重置筛选</t-button>
      </div>
    </section>

    <section v-if="adding" class="schedule-panel add-panel" aria-label="添加排课表单">
      <div class="panel-heading"><div><span class="section-index">01</span><h2>添加排课</h2><p>选择课程，确定上课时间与教室。</p></div><span class="panel-tag"><t-icon name="secured" /> 自动校验时间冲突</span></div>
      <div class="schedule-form">
        <div class="field form-course"><label for="schedule-new-course">课程 <em>*</em></label><t-select input-id="schedule-new-course" v-model="form.course_id" :options="courseOptions" placeholder="请选择要安排的课程" filterable aria-label="排课课程"/><span v-if="selectedCourse" class="field-hint">{{ selectedCourse.teacher_name || '授课教师待确认' }} · {{ selectedCourse.class_name || '关联班级' }}</span></div>
        <div class="field"><label for="schedule-weekday">上课星期</label><t-select input-id="schedule-weekday" v-model="form.weekday" :options="weekdayOptions" aria-label="上课星期"/></div>
        <div class="field"><label for="schedule-start">开始节次</label><t-input-number id="schedule-start" v-model="form.period_start" :min="1" :max="12" aria-label="开始节次"/></div>
        <div class="field"><label for="schedule-count">连堂节数</label><t-input-number id="schedule-count" v-model="form.period_count" :min="1" :max="4" aria-label="连堂节数"/></div>
        <div class="field"><label for="schedule-room">上课教室 <em>*</em></label><t-input id="schedule-room" v-model="form.room" placeholder="例如：A201" maxlength="50" aria-label="上课教室"/></div>
        <div class="field"><label for="schedule-weeks">教学周次 <em>*</em></label><t-input id="schedule-weeks" v-model="form.week_pattern" placeholder="例如：1-16周" maxlength="50" aria-label="教学周次"/></div>
      </div>
      <p v-if="formError" class="form-error" role="alert"><t-icon name="error-circle" />{{ formError }}</p>
      <footer class="form-footer"><p><t-icon name="info-circle" /> 同一教师、教室或班级的同时段安排将校验冲突。</p><div><t-button variant="outline" theme="default" @click="adding=false">取消</t-button><t-button theme="primary" :loading="busy" @click="submit">保存排课</t-button></div></footer>
    </section>

    <section class="schedule-panel timetable-panel">
      <div class="table-heading"><div><h2>{{ view === 'week' ? '周课表' : '排课列表' }}</h2><p>{{ hasFilters ? '当前筛选结果' : '全部教学安排' }}<span class="heading-dot">·</span>{{ filtered.length }} 条安排</p></div><div class="view-switch" role="group" aria-label="课表显示方式"><button :class="{active:view==='week'}" :aria-pressed="view==='week'" @click="view='week'"><t-icon name="calendar" />周课表</button><button :class="{active:view==='list'}" :aria-pressed="view==='list'" @click="view='list'"><t-icon name="view-list" />列表</button></div></div>
      <div v-if="loadError" class="schedule-empty" role="alert"><t-icon name="error-circle"/><h3>暂时无法加载课表</h3><p>{{ loadError }}</p><t-button variant="outline" @click="load">重新加载</t-button></div>
      <div v-else-if="busy && !slots.length" class="schedule-empty" role="status"><t-loading size="medium"/><p>正在加载教学安排…</p></div>
      <template v-else-if="filtered.length">
        <div v-if="view==='week'" class="timetable-scroll" tabindex="0" role="region" aria-label="每周十二节课程表，可左右滚动">
          <div class="timetable">
            <div class="tt-corner" style="grid-column:1;grid-row:1">节次</div>
            <div v-for="d in 7" :key="d" class="tt-head" :class="{weekend:d>5}" :style="{gridColumn:d+1,gridRow:1}"><span>{{ weekdayNames[d] }}</span><small>{{ ['MON','TUE','WED','THU','FRI','SAT','SUN'][d-1] }}</small></div>
            <template v-for="p in 12" :key="'p'+p">
              <div class="tt-period" :style="{gridRow:p+1,gridColumn:1}"><strong>{{ String(p).padStart(2,'0') }}</strong><small>第 {{ p }} 节</small></div>
              <div v-for="d in 7" :key="d" class="tt-cell" :class="{weekend:d>5, 'period-divider':p===4||p===8}" :style="{gridRow:p+1,gridColumn:d+1}"/>
            </template>
            <div v-for="s in positioned" :key="s.id" class="tt-block" :class="'tone-'+courseTone(s)" :title="[s.course_name,s.class_name,s.teacher_name,s.location,s.weeks].filter(Boolean).join(' · ')" :style="{gridColumn:s.weekday+1,gridRow:s.start_section+1+' / span '+s.span}">
              <strong>{{ s.course_name }}</strong><span v-if="s.class_name">{{ s.class_name }}</span><span>{{ s.teacher_name || '教师待确认' }}</span><span class="block-location"><t-icon name="location" />{{ s.location || '教室待确认' }}</span><small>{{ s.weeks }}<i>第 {{ s.start_section }}–{{ s.end_section || s.start_section }} 节</i></small>
            </div>
          </div>
        </div>
        <div v-else class="schedule-list">
          <article v-for="s in sorted" :key="s.id" class="schedule-row"><div class="row-day"><strong>{{ weekdayNames[s.weekday] || '未设置' }}</strong><span>第 {{ s.start_section }}–{{ s.end_section || s.start_section }} 节</span></div><div class="row-course"><h3>{{ s.course_name }}</h3><p>{{ s.teacher_name || '教师待确认' }}<span v-if="s.class_name"> · {{ s.class_name }}</span></p></div><span class="row-room"><t-icon name="location"/>{{ s.location || '教室待确认' }}</span><span class="row-weeks">{{ s.weeks }}</span></article>
        </div>
        <div class="table-note"><span><i></i>课程安排</span><p>{{ view==='week' ? '按星期与节次展示；窄屏可左右滑动查看完整课表。多班级同时段安排可切换列表查看。' : '按星期、开始节次排序，展示当前筛选下的全部安排。' }}</p></div>
      </template>
      <div v-else class="schedule-empty"><span class="empty-calendar"><t-icon name="calendar"/></span><h3>{{ hasFilters ? '当前筛选下暂无安排' : '从第一堂课，开始安排' }}</h3><p>{{ hasFilters ? '试试其他班级、教师或课程，或清除筛选查看全部课表。' : '添加课程时间与教室后，完整周课表会显示在这里。' }}</p><t-button v-if="hasFilters" variant="outline" @click="resetFilters">清除筛选</t-button><t-button v-else theme="primary" @click="adding=true">添加第一条排课</t-button></div>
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
  class_id?: string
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
const view = ref<'week' | 'list'>('week')
const loadError = ref('')
const hasFilters = computed(() => Object.values(filter.value).some(Boolean))
function resetFilters() { filter.value = {class_id: '', teacher_id: '', course_id: ''} }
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

const sorted = computed(() => [...filtered.value].sort((a,b) => a.weekday - b.weekday || a.start_section - b.start_section))
const courseCount = computed(() => new Set(filtered.value.map(s => s.course_id || s.course_name)).size)
const roomCount = computed(() => new Set(filtered.value.map(s => s.location).filter(Boolean)).size)
const activeDays = computed(() => new Set(filtered.value.map(s => s.weekday)).size)
const selectedCourse = computed(() => courses.value.find(c => c.id === form.value.course_id))
const courseTone = (s: Slot) => (courses.value.findIndex(c => c.id === s.course_id) + 6) % 4
async function load() {
  busy.value = true
  loadError.value = '' 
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
  } catch (e: any) {
    loadError.value = e?.response?.data?.message || e?.message || '课表加载失败，请稍后重试'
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
.schedule-page{width:100%;flex:1;min-height:0;overflow:auto;box-sizing:border-box;padding:32px clamp(22px,3vw,48px) 48px;background:var(--td-bg-color-page,#f4f6f8);color:var(--td-text-color-primary,#21374e)}
.schedule-page>*{max-width:1440px;margin-left:auto;margin-right:auto}.schedule-header{display:flex;align-items:center;justify-content:space-between;gap:24px;margin-bottom:28px}.page-eyebrow{display:block;color:var(--td-text-color-secondary);font-size:10px;font-weight:500;letter-spacing:1.8px;margin-bottom:10px}.schedule-header h1{font-size:28px;font-weight:600;line-height:1.4;letter-spacing:.5px;margin:0 0 8px}.schedule-header p{font-size:13px;color:var(--td-text-color-secondary);margin:0;line-height:1.8}.schedule-header :deep(.t-button){border-radius:9px;font-size:13px;height:40px;flex-shrink:0}
.schedule-summary{display:grid;grid-template-columns:repeat(4,1fr);gap:16px;margin-bottom:22px}.schedule-summary>div{display:flex;align-items:center;gap:15px;padding:20px 24px;background:var(--td-bg-color-container);border:1px solid var(--td-component-border,#e5eaf0);border-radius:12px}.summary-icon{display:flex;align-items:center;justify-content:center;width:42px;height:42px;border-radius:12px;background:#f7eeee;color:#a34748;font-size:20px;flex-shrink:0}.schedule-summary>div:nth-child(2) .summary-icon{background:#edf2f6;color:#5f7a93}.schedule-summary>div:nth-child(3) .summary-icon{background:#edf4f0;color:#618775}.schedule-summary>div:nth-child(4) .summary-icon{background:#f5f0e9;color:#9c815e}.schedule-summary>div>div{display:flex;flex-direction:column;gap:6px}.schedule-summary>div>div>span{font-size:12px;color:var(--td-text-color-secondary)}.schedule-summary strong{font-size:26px;font-weight:600;line-height:1;font-variant-numeric:tabular-nums}.schedule-summary small{font-size:11px;font-weight:400;color:var(--td-text-color-secondary);margin-left:8px}
.schedule-panel{background:var(--td-bg-color-container);border:1px solid var(--td-component-border,#e5eaf0);border-radius:12px;padding:24px;margin-bottom:22px;box-sizing:border-box;box-shadow:0 2px 5px #21374e02}.filter-intro{display:flex;align-items:center;gap:8px;margin-bottom:18px}.filter-intro>.t-icon{color:#ac272a}.filter-intro strong{font-size:13px;font-weight:500}.filter-intro span{font-size:11px;color:var(--td-text-color-secondary);margin-left:4px}.filter-fields{display:grid;grid-template-columns:repeat(3,minmax(0,1fr)) auto;gap:20px;align-items:end}.field{display:flex;flex-direction:column;gap:9px;min-width:0}.field label{font-size:12px;font-weight:500;line-height:1.6;color:var(--td-text-color-primary)}.field em{font-style:normal;color:#ac272a;margin-left:3px}.field :deep(.t-select),.field :deep(.t-input-number){width:100%;min-width:0}.field :deep(.t-input){height:38px;border-radius:7px;background:var(--td-bg-color-container);border-color:var(--td-component-border)}.field :deep(.t-input-number .t-input){height:36px}.filter-fields>.t-button{height:38px;font-size:12px}.field-hint{font-size:11px;color:var(--td-text-color-secondary);line-height:1.6}
.panel-heading{display:flex;justify-content:space-between;align-items:center;gap:20px;margin-bottom:24px;padding-bottom:20px;border-bottom:1px solid var(--td-component-border)}.panel-heading>div{display:flex;align-items:center;flex-wrap:wrap;gap:10px}.section-index{background:#fbf1f0;color:#ac272a;border-radius:6px;padding:5px 7px;font-size:11px;letter-spacing:1px}.panel-heading h2,.table-heading h2{font-size:17px;margin:0;font-weight:600}.panel-heading p{font-size:12px;color:var(--td-text-color-secondary);margin:0 0 0 8px}.panel-tag{font-size:11px;white-space:nowrap;display:flex;gap:5px;align-items:center;color:#648174}.schedule-form{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:22px 20px;align-items:start}.form-course{grid-column:span 2}.form-footer{display:flex;justify-content:space-between;align-items:center;gap:20px;margin-top:26px;padding-top:20px;border-top:1px solid var(--td-component-border)}.form-footer p{display:flex;align-items:center;gap:7px;margin:0;font-size:11px;line-height:1.8;color:var(--td-text-color-secondary)}.form-footer>div{display:flex;gap:10px;flex-shrink:0}.form-footer :deep(.t-button){border-radius:7px;font-size:12px;height:36px}.form-error{display:flex;gap:8px;align-items:center;border-radius:7px;padding:12px;background:#fbefef;color:#ac272a;font-size:12px;line-height:1.8}
.timetable-panel{padding:0;overflow:hidden}.table-heading{display:flex;justify-content:space-between;align-items:center;gap:18px;padding:23px 24px}.table-heading p{font-size:11px;color:var(--td-text-color-secondary);margin:8px 0 0}.heading-dot{padding:0 8px;color:#b5bec8}.view-switch{display:flex;gap:3px;padding:4px;border:1px solid var(--td-component-border);border-radius:8px;background:var(--td-bg-color-page)}.view-switch button{display:flex;align-items:center;justify-content:center;gap:6px;border:0;border-radius:5px;background:transparent;color:var(--td-text-color-secondary);font:inherit;font-size:12px;padding:7px 12px;cursor:pointer;white-space:nowrap}.view-switch button.active{color:#ac272a;background:var(--td-bg-color-container);box-shadow:0 1px 4px #21374e10}
.timetable-scroll{overflow:auto;margin:0 24px;border:1px solid var(--td-component-border,#e5eaf0);border-radius:10px}.timetable{display:grid;grid-template-columns:60px repeat(7,minmax(100px,1fr));grid-template-rows:58px repeat(12,minmax(69px,auto));gap:1px;background:var(--td-component-border,#e8edf1);min-width:780px}.tt-corner,.tt-head,.tt-period,.tt-cell{background:var(--td-bg-color-container);min-width:0}.tt-head,.tt-corner{background:var(--td-bg-color-page);display:flex;align-items:center;justify-content:center;flex-direction:column;gap:4px;font-size:12px;font-weight:500}.tt-head small{font-size:9px;color:#9aa6b2;font-weight:400;letter-spacing:1px}.tt-head.weekend{color:#939eaa}.tt-period{display:flex;flex-direction:column;align-items:center;justify-content:center;gap:4px;background:var(--td-bg-color-page);color:var(--td-text-color-secondary)}.tt-period strong{font-size:14px;font-weight:500;font-variant-numeric:tabular-nums}.tt-period small{font-size:9px;color:#99a5b2}.tt-cell.weekend{background:var(--td-bg-color-page)}.period-divider{border-bottom:2px solid var(--td-component-border)}
.tt-block{z-index:1;min-width:0;overflow:hidden;margin:5px;padding:10px 9px;background:#f7ebea;border-left:3px solid #b96360;border-radius:7px;display:flex;flex-direction:column;gap:5px;color:#6a3536}.tt-block.tone-1{background:#eaf0f5;border-color:#6e8da6;color:#38536a}.tt-block.tone-2{background:#edf3ee;border-color:#73957e;color:#405e4b}.tt-block.tone-3{background:#f6f0e6;border-color:#b3986c;color:#725d3c}.tt-block strong{font-size:12px;font-weight:600;line-height:1.6;overflow-wrap:anywhere}.tt-block>span{font-size:10px;line-height:1.5;opacity:.85}.block-location{display:flex;align-items:center;gap:3px}.tt-block small{font-size:9px;line-height:1.6;margin-top:auto;opacity:.7}.tt-block i{font-style:normal;display:block}.table-note{display:flex;align-items:center;gap:20px;padding:18px 24px;color:var(--td-text-color-secondary);font-size:10px;line-height:1.8}.table-note>span{display:flex;align-items:center;gap:6px;white-space:nowrap}.table-note i{display:block;width:7px;height:7px;background:#b96360;border-radius:2px}.table-note p{margin:0}
.schedule-list{padding:0 24px}.schedule-row{display:grid;grid-template-columns:100px minmax(0,1fr) 140px 100px;align-items:center;gap:20px;border-top:1px solid var(--td-component-border);padding:20px 12px}.row-day{display:flex;flex-direction:column;gap:6px}.row-day strong{font-weight:500;font-size:13px}.row-day span,.row-course p{font-size:11px;color:var(--td-text-color-secondary)}.row-course{min-width:0}.row-course h3{font-size:14px;font-weight:500;margin:0 0 7px;line-height:1.6}.row-course p{margin:0;line-height:1.8}.row-room{display:flex;align-items:center;gap:6px;font-size:12px;color:var(--td-text-color-secondary)}.row-weeks{font-size:11px;color:var(--td-text-color-secondary)}.schedule-empty{display:flex;flex-direction:column;align-items:center;text-align:center;padding:60px 24px 70px}.empty-calendar{display:flex;align-items:center;justify-content:center;width:62px;height:62px;border:1px solid var(--td-component-border);border-radius:18px;background:var(--td-bg-color-page);color:#8798a9;font-size:28px;margin-bottom:20px}.schedule-empty h3{font-size:16px;font-weight:500;margin:0 0 10px}.schedule-empty p{font-size:12px;line-height:1.9;color:var(--td-text-color-secondary);margin:0 0 24px;max-width:360px}.schedule-empty :deep(.t-button){font-size:12px;border-radius:7px}.schedule-page button:focus-visible,.timetable-scroll:focus-visible{outline:2px solid #ac272a;outline-offset:3px}
@media(max-width:1100px){.schedule-summary{gap:12px}.schedule-summary>div{padding:18px 16px;gap:10px}.summary-icon{width:34px;height:34px;font-size:17px}.schedule-form{grid-template-columns:repeat(3,minmax(0,1fr))}.form-course{grid-column:span 2}.panel-heading p{display:none}}
@media(max-width:760px){.schedule-page{padding:24px 18px 32px}.schedule-header{gap:16px;align-items:flex-start;margin-bottom:22px}.schedule-header h1{font-size:24px}.page-eyebrow{font-size:9px;letter-spacing:1.1px}.schedule-header p{font-size:12px}.schedule-header :deep(.t-button){height:36px;font-size:12px;padding:0 12px;margin-top:24px}.schedule-summary{grid-template-columns:repeat(2,minmax(0,1fr));gap:10px;margin-bottom:18px}.schedule-summary>div{padding:16px 14px;gap:12px}.schedule-summary strong{font-size:24px}.schedule-summary small{font-size:10px;margin-left:5px}.schedule-summary>div>div>span{font-size:11px}.summary-icon{width:34px;height:34px;border-radius:10px}.schedule-panel{padding:20px 16px;margin-bottom:18px}.filter-intro{margin-bottom:18px}.filter-intro span{display:none}.filter-fields{grid-template-columns:1fr;gap:16px}.filter-fields>.t-button{justify-self:end;height:28px}.schedule-form{grid-template-columns:repeat(2,minmax(0,1fr));gap:18px 12px}.form-course{grid-column:1 / -1}.panel-heading{gap:10px;align-items:flex-start;padding-bottom:16px;margin-bottom:20px}.panel-heading>div{gap:8px}.panel-heading h2{font-size:15px}.panel-tag{font-size:9px;gap:3px;margin-top:8px}.form-footer{flex-direction:column;align-items:stretch;gap:18px;margin-top:22px;padding-top:18px}.form-footer p{font-size:10px;align-items:flex-start}.form-footer>div{justify-content:flex-end}.timetable-panel{padding:0}.table-heading{padding:20px 16px;gap:12px}.table-heading h2{font-size:16px}.table-heading p{font-size:10px}.view-switch button{font-size:11px;padding:6px 8px;gap:4px}.view-switch{padding:3px}.timetable-scroll{margin:0 16px}.table-note{padding:15px 16px;align-items:flex-start;gap:12px;font-size:10px}.schedule-list{padding:0 16px}.schedule-row{grid-template-columns:74px minmax(0,1fr);gap:8px 15px;padding:18px 2px}.row-day{grid-row:span 2}.row-course h3{font-size:13px}.row-room{grid-column:2;display:inline-flex;font-size:11px}.row-weeks{grid-column:2;font-size:10px}.schedule-empty{padding:44px 24px 50px}}
@media(prefers-reduced-motion:reduce){.schedule-page *{transition:none!important}}
</style>
