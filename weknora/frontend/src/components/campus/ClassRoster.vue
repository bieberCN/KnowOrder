<script setup lang="ts">
import {ref,computed,watch} from 'vue'
import {campusAPI as api} from '@/api/campus'

const props=defineProps<{classId:string;className:string}>()
const students=ref<{user_id:string;name:string;email:string;student_no:string}[]>([])
const grades=ref<any[]>([])
const tab=ref<'roster'|'grades'>('roster')
const busy=ref(false)
const error=ref('')
const errMsg=(e:any)=>e?.response?.data?.message||e?.message||'操作失败，请稍后重试'
const rosterColumns=[
  {colKey:'student_no',title:'学号',width:140,className:'ko-cell-mono'},
  {colKey:'name',title:'姓名'},
  {colKey:'email',title:'邮箱',ellipsis:true},
]
// 成绩矩阵:列 = 该班出现过的全部课程(代码+学期),行 = 学生
const courseKeys=computed(()=>{
  const seen:any[]=[]
  const keyed=new Set<string>()
  for(const g of grades.value){
    if(!g.course_code)continue
    const k=g.course_code+'|'+g.term
    if(keyed.has(k))continue
    keyed.add(k)
    seen.push({key:k,code:g.course_code,name:g.course_name,term:g.term})
  }
  return seen
})
const gradeColumns=computed(()=>[
  {colKey:'student_no',title:'学号',width:130,className:'ko-cell-mono'},
  {colKey:'name',title:'姓名',width:120},
  ...courseKeys.value.map(c=>({colKey:c.key,title:`${c.name}（${c.code}）`,width:150,align:'center' as const})),
])
const gradeMatrix=computed(()=>{
  const byStudent=new Map<string,Record<string,any>>()
  for(const g of grades.value){
    let row=byStudent.get(g.student_id)
    if(!row){row={student_id:g.student_id,student_no:g.student_no,name:g.name};byStudent.set(g.student_id,row)}
    if(g.course_code)row[g.course_code+'|'+g.term]=g
  }
  return [...byStudent.values()]
})
function scoreCell(row:any,key:string){
  const g=row[key]
  if(!g||g.final_score==null||g.final_score<0)return '—'
  return `${g.final_score} 分`+(g.credit?`（${g.credit} 学分）`:'')
}
async function load(){
  busy.value=true;error.value=''
  try{
    const [s,g]=await Promise.all([api.classStudents(props.classId),api.classGrades(props.classId)])
    students.value=s;grades.value=g
  }catch(e){error.value=errMsg(e)}finally{busy.value=false}
}
watch(()=>props.classId,(n,o)=>{if(n&&n!==o)void load()},{immediate:true})
</script>
<template>
<div class="ko-roster" :aria-busy="busy">
  <div class="ko-panel-head">
    <div><h2 class="ko-panel-title">{{className}} · 共 {{students.length}} 人</h2><p class="ko-panel-sub">名单来自班级学籍绑定;成绩仅显示已正式发布的课程成绩。</p></div>
  </div>
  <p v-if="error" class="ko-error-bar" role="alert">{{error}}</p>
  <div class="ko-roster-tabs" role="tablist">
    <button role="tab" :class="{active:tab==='roster'}" @click="tab='roster'">学生名单</button>
    <button role="tab" :class="{active:tab==='grades'}" @click="tab='grades'">成绩</button>
  </div>
  <div v-if="busy" class="ko-table-empty">正在加载名单与成绩…</div>
  <template v-else-if="tab==='roster'">
    <t-table v-if="students.length" :data="students" :columns="rosterColumns" row-key="user_id" size="medium">
      <template #student_no="{row}"><span class="ko-mono">{{row.student_no}}</span></template>
      <template #email="{row}"><span class="ko-mono">{{row.email}}</span></template>
    </t-table>
    <div v-else class="ko-empty">
      <t-icon name="usergroup" size="30px" class="ko-empty-icon"/>
      <h3>班级暂无学生</h3>
      <p>学生凭院系邀请码注册并选择该班级后，即出现在名单中。</p>
    </div>
  </template>
  <template v-else>
    <t-table v-if="gradeMatrix.length" :data="gradeMatrix" :columns="gradeColumns" row-key="student_id" size="medium" table-layout="auto">
      <template #student_no="{row}"><span class="ko-mono">{{row.student_no}}</span></template>
      <template v-for="c in courseKeys" :key="c.key" #[c.key]="{row}"><span class="ko-grade-cell">{{scoreCell(row,c.key)}}</span></template>
    </t-table>
    <div v-else class="ko-empty">
      <t-icon name="chart-bar" size="30px" class="ko-empty-icon"/>
      <h3>暂无成绩数据</h3>
      <p>课程成绩提交并经教务审核发布后，这里显示该班学生的成绩矩阵。</p>
    </div>
  </template>
</div>
</template>
<style scoped>
.ko-roster .ko-roster-tabs{display:flex;gap:4px;border-bottom:1px solid var(--ko-line-soft);margin-bottom:14px}
.ko-roster .ko-roster-tabs button{border:0;background:transparent;padding:9px 14px;font:inherit;font-size:13px;font-weight:500;color:var(--ko-text-secondary);cursor:pointer;border-bottom:2px solid transparent;margin-bottom:-1px}
.ko-roster .ko-roster-tabs button.active{color:var(--ko-red-7);border-bottom-color:var(--ko-red-7)}
.ko-grade-cell{font-variant-numeric:tabular-nums;font-size:12px;color:var(--ko-text-primary)}
.ko-roster .ko-table-empty{padding:24px 12px;text-align:center;font-size:13px;color:var(--ko-text-secondary)}
.ko-roster .ko-empty{padding:36px 20px}
</style>
