<script setup lang="ts">
import {ref,computed,onMounted,watch} from 'vue'
import {useRouter} from 'vue-router'
import {MessagePlugin} from 'tdesign-vue-next'
import {useCampusStore} from '@/stores/campus'
import {campusAPI as api,type CampusClass,type CampusDepartment,type CampusMajor} from '@/api/campus'
import ClassRoster from '@/components/campus/ClassRoster.vue'

const campus=useCampusStore(),router=useRouter()
const classes=ref<CampusClass[]>([])
const deps=ref<CampusDepartment[]>([])
const majors=ref<CampusMajor[]>([])
const busy=ref(false),submitting=ref(false),error=ref(''),ready=ref(false)
const drawer=ref(false),q=ref('')
const rosterClass=ref<CampusClass|null>(null)
const rosterVisible=ref(false)
const form=ref({name:'',department_id:'',major:'',admission_year:2026,program_version:'2026版'})
const isAcademic=computed(()=>campus.availablePortals.includes('academic'))
const errMsg=(e:any)=>e?.response?.data?.message||e?.message||'操作失败，请稍后重试'
const deptOptions=computed(()=>deps.value.map(d=>({label:d.name,value:d.id})))
const majorOptions=computed(()=>majors.value.map(m=>({label:`${m.name}（${m.code}）`,value:m.name})))
const yearOptions=[2026,2025,2024,2023].map(y=>({label:`${y} 年入学`,value:y}))
const programOptions=['2026版','2025版','2024版','2023版'].map(p=>({label:p,value:p}))
const classRules={
  name:[{required:true,message:'请填写班级名称',trigger:'blur'}],
  department_id:[{required:true,message:'请选择所属院系',trigger:'change'}],
  major:[{required:true,message:'请选择专业',trigger:'change'}],
  admission_year:[{required:true,message:'请选择入学年份',trigger:'change'}],
  program_version:[{required:true,message:'请选择培养方案',trigger:'change'}],
}
const columns=[
  {colKey:'name',title:'班级名称',ellipsis:true},
  {colKey:'major',title:'专业',ellipsis:true},
  {colKey:'admission_year',title:'入学年份',width:96,align:'right',className:'ko-cell-num'},
  {colKey:'program_version',title:'培养方案',width:120},
]
const filtered=computed(()=>{const s=q.value.trim().toLowerCase();if(!s)return classes.value;return classes.value.filter(c=>(c.name+' '+c.major+' '+c.admission_year+' '+c.program_version).toLowerCase().includes(s))})
async function run(fn:()=>Promise<void>){if(busy.value)return;busy.value=true;error.value='';try{await fn()}catch(e){error.value=errMsg(e)}finally{busy.value=false}}
async function load(){const [cs,ds]=await Promise.all([api.classes(campus.schoolId),api.departments(campus.schoolId)]);classes.value=cs;deps.value=ds;ready.value=true}
async function onDepChange(){form.value.major='';if(!form.value.department_id){majors.value=[];return}await run(async()=>{majors.value=await api.majors(campus.schoolId,form.value.department_id)})}
function openDrawer(){form.value={name:'',department_id:'',major:'',admission_year:2026,program_version:'2026版'};majors.value=[];drawer.value=true}
function openRoster(row:CampusClass){rosterClass.value=row;rosterVisible.value=true}
async function submitClass(ctx:any){if(ctx.validateResult!==true)return;submitting.value=true;try{await api.createClass({school_id:campus.schoolId,name:form.value.name.trim(),major:form.value.major,admission_year:form.value.admission_year,program_version:form.value.program_version});MessagePlugin.success('班级已创建');drawer.value=false;await load()}catch(e){MessagePlugin.error(errMsg(e))}finally{submitting.value=false}}
async function boot(){try{await campus.load()}catch{return}if(isAcademic.value)await run(load)}
onMounted(boot)
watch(()=>campus.schoolId,(n,o)=>{if(n&&n!==o&&isAcademic.value)void run(load)})
</script>
<template>
<div class="ko-page" :aria-busy="busy">
  <header class="ko-header"><h1>班级</h1><p>班级挂院系与专业，学生凭院系邀请码注册时选择班级归属；班级也是课程与排课的最小组织单元。</p></header>

  <div v-if="error||campus.error" class="ko-error-bar" role="alert"><span>{{error||campus.error}}</span><span class="ko-error-actions"><t-button theme="danger" variant="text" :disabled="busy" @click="boot">重试</t-button></span></div>

  <section v-if="!campus.loaded||(!ready&&!error)" class="ko-panel ko-table-empty">正在加载班级数据…</section>
  <section v-else-if="!isAcademic" class="ko-panel">
    <div class="ko-empty">
      <t-icon name="lock-on" size="34px" class="ko-empty-icon"/>
      <h3>此模块仅教务可见</h3>
      <p>「教学组织」只对教务身份开放。当前账号没有教务权限，页面不渲染任何管理控件。</p>
      <div class="ko-empty-actions"><t-button variant="outline" theme="primary" @click="router.push('/platform/campus')">返回校园工作台</t-button></div>
    </div>
  </section>
  <template v-else-if="ready">
    <section class="ko-panel">
      <div class="ko-toolbar">
        <div class="ko-toolbar-left">
          <t-input v-model="q" placeholder="搜索班级名称、专业" clearable style="width:280px"><template #prefix-icon><t-icon name="search"/></template></t-input>
          <span class="ko-count">共 <span class="ko-num">{{classes.length}}</span> 条</span>
        </div>
        <t-button v-if="classes.length" theme="primary" @click="openDrawer"><template #icon><t-icon name="add"/></template>新建班级</t-button>
      </div>
      <t-table v-if="classes.length" :data="filtered" :columns="columns" row-key="id" size="medium" :hover="true" @row-click="({row}:{row:CampusClass})=>openRoster(row)">
        <template #name="{row}"><span class="ko-roster-link">{{row.name}}</span></template>
      </t-table>
      <div v-else-if="!busy" class="ko-empty">
        <t-icon name="usergroup-add" size="34px" class="ko-empty-icon"/>
        <h3>还没有班级</h3>
        <p>建立第一个班级后，学生凭院系邀请码注册时才能选择归属班级；班级也是后续挂课程与排课的前提。</p>
        <div class="ko-empty-actions"><t-button theme="primary" :disabled="busy" @click="openDrawer">新建第一个班级</t-button></div>
      </div>
      <p v-if="classes.length" class="ko-form-hint" style="margin-top:10px">点击班级名称查看该班学生名单与成绩。</p>
    </section>
  </template>

  <t-drawer v-model:visible="drawer" header="新建班级" size="520px" :footer="false" :close-on-overlay-click="false" destroy-on-close>
    <t-form ref="classFormRef" :data="form" :rules="classRules" label-align="top" @submit="submitClass">
      <t-form-item label="班级名称" name="name"><t-input v-model="form.name" placeholder="例如：计算机科学与技术2601班" :maxlength="100"/></t-form-item>
      <t-form-item label="所属院系" name="department_id"><t-select v-model="form.department_id" :options="deptOptions" placeholder="选择院系" filterable clearable @change="onDepChange"/></t-form-item>
      <t-form-item label="专业" name="major">
        <t-select v-model="form.major" :options="majorOptions" placeholder="选择专业" filterable clearable :disabled="!form.department_id"/>
        <p v-if="form.department_id&&!majors.length&&!busy" class="ko-form-hint" style="margin-top:8px">该院系还没有专业，请先在「院系与专业」中建立专业。</p>
      </t-form-item>
      <t-form-item label="入学年份" name="admission_year"><t-select v-model="form.admission_year" :options="yearOptions"/></t-form-item>
      <t-form-item label="培养方案" name="program_version"><t-select v-model="form.program_version" :options="programOptions"/></t-form-item>
      <div class="ko-form-actions"><t-button variant="outline" theme="primary" @click="drawer=false">取消</t-button><t-button theme="primary" type="submit" :loading="submitting">创建</t-button></div>
    </t-form>
  </t-drawer>

  <t-drawer v-model:visible="rosterVisible" :header="'班级详情'" size="820px" :footer="false" destroy-on-close>
    <ClassRoster v-if="rosterClass" :class-id="rosterClass.id" :class-name="rosterClass.name"/>
  </t-drawer>
</div>
</template>
<style src="./teaching-org.css"></style>
<style scoped>
.ko-page :deep(.t-table td.ko-cell-num){text-align:right}
.ko-page :deep(.t-table th.ko-cell-num){text-align:right}
.ko-page :deep(.ko-roster-link){color:var(--ko-red-7);cursor:pointer}
.ko-page :deep(.t-table tbody tr){cursor:pointer}
</style>
