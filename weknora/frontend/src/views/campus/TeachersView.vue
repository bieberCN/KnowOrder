<script setup lang="ts">
import {ref,computed,onMounted,watch} from 'vue'
import {useRouter} from 'vue-router'
import {MessagePlugin} from 'tdesign-vue-next'
import {useCampusStore} from '@/stores/campus'
import {campusAPI as api,type CampusDepartment,type TeacherInvite,type TeacherInviteCreated} from '@/api/campus'

interface RoleUser{user_id:string;email:string;name:string;role:string;active:boolean;teacher_no:string;department_name:string;seen_at:string}
const campus=useCampusStore(),router=useRouter()
const roles=ref<RoleUser[]>([])
const deps=ref<CampusDepartment[]>([])
const teacherInvites=ref<TeacherInvite[]>([])
const busy=ref(false),generating=ref(false),error=ref(''),ready=ref(false)
const tokenDialog=ref(false)
const created=ref<TeacherInviteCreated|null>(null)
const inviteForm=ref({valid_days:7,max_uses:40,department_id:''})
const isAcademic=computed(()=>campus.availablePortals.includes('academic'))
const errMsg=(e:any)=>e?.response?.data?.message||e?.message||'操作失败，请稍后重试'
const teacherOptions=computed(()=>deps.value.map(d=>({label:d.name,value:d.id})))
const dayOptions=[1,3,7,14,30].map(d=>({label:`${d} 天`,value:d}))
const fmtDate=(s:string)=>new Date(s).toLocaleString('zh-CN',{hour12:false})
const teachers=computed(()=>roles.value.filter(r=>r.role==='teacher'))
const teacherColumns=[
  {colKey:'name',title:'姓名'},
  {colKey:'email',title:'邮箱',ellipsis:true},
  {colKey:'teacher_no',title:'工号'},
  {colKey:'department_name',title:'院系'},
  {colKey:'active',title:'状态',width:88},
  {colKey:'seen_at',title:'最近活跃',width:170},
]
function inviteStatus(i:TeacherInvite):{label:string;theme:'success'|'warning'|'danger'|'default'}{
  if(i.revoked)return {label:'已撤销',theme:'danger'}
  if(new Date(i.expires_at).getTime()<Date.now())return {label:'已过期',theme:'default'}
  if(i.uses>=i.max_uses)return {label:'已用尽',theme:'warning'}
  return {label:'有效',theme:'success'}
}
const inviteColumns=[
  {colKey:'created_at',title:'生成时间',width:170},
  {colKey:'department_name',title:'限定院系',ellipsis:true},
  {colKey:'uses',title:'已用',width:64,align:'right',className:'ko-cell-num'},
  {colKey:'max_uses',title:'上限',width:64,align:'right',className:'ko-cell-num'},
  {colKey:'remaining',title:'剩余',width:64,align:'right',className:'ko-cell-num'},
  {colKey:'expires_at',title:'有效期至',width:170},
  {colKey:'status',title:'状态',width:88},
]
async function run(fn:()=>Promise<void>){if(busy.value)return;busy.value=true;error.value='';try{await fn()}catch(e){error.value=errMsg(e)}finally{busy.value=false}}
async function load(){const [rs,ds,ts]=await Promise.all([api.roles(campus.schoolId),api.departments(campus.schoolId),api.teacherInvites(campus.schoolId)]);roles.value=rs;deps.value=ds;teacherInvites.value=ts;ready.value=true}
async function generate(){generating.value=true;try{created.value=await api.createTeacherInvite(campus.schoolId,{department_id:inviteForm.value.department_id||undefined,valid_days:inviteForm.value.valid_days,max_uses:inviteForm.value.max_uses});tokenDialog.value=true;teacherInvites.value=await api.teacherInvites(campus.schoolId);MessagePlugin.success('教师邀请码已生成')}catch(e){MessagePlugin.error(errMsg(e))}finally{generating.value=false}}
async function copyText(text:string,ok:string){if(!text)return;try{await navigator.clipboard.writeText(text);MessagePlugin.success(ok)}catch{const ta=document.createElement('textarea');ta.value=text;document.body.appendChild(ta);ta.select();try{document.execCommand('copy');MessagePlugin.success(ok)}catch{MessagePlugin.error('复制失败，请手动选择复制')}finally{document.body.removeChild(ta)}}}
function fullLink(joinPath:string){return joinPath?location.origin+joinPath:''}
async function boot(){try{await campus.load()}catch{return}if(isAcademic.value)await run(load)}
onMounted(boot)
watch(()=>campus.schoolId,(n,o)=>{if(n&&n!==o&&isAcademic.value)void run(load)})
</script>
<template>
<div class="ko-page" :aria-busy="busy">
  <header class="ko-header"><h1>教师管理</h1><p>查看本校教师账号;生成教师邀请码,教师凭码自助开通账号。任教课程分配在「课程」中进行。</p></header>

  <div v-if="error||campus.error" class="ko-error-bar" role="alert"><span>{{error||campus.error}}</span><span class="ko-error-actions"><t-button theme="danger" variant="text" :disabled="busy" @click="boot">重试</t-button></span></div>

  <section v-if="!campus.loaded||(!ready&&!error)" class="ko-panel ko-table-empty">正在加载教师数据…</section>
  <section v-else-if="!isAcademic" class="ko-panel">
    <div class="ko-empty">
      <t-icon name="lock-on" size="34px" class="ko-empty-icon"/>
      <h3>此模块仅教务可见</h3>
      <p>「教师管理」只对教务身份开放。当前账号没有教务权限，页面不渲染任何管理控件。</p>
      <div class="ko-empty-actions"><t-button variant="outline" theme="primary" @click="router.push('/platform/campus')">返回校园工作台</t-button></div>
    </div>
  </section>
  <template v-else-if="ready">
    <section class="ko-panel">
      <div class="ko-panel-head">
        <div><h2 class="ko-panel-title">教师列表</h2><p class="ko-panel-sub">已取得本校教师身份的账号;工号与院系来自教师自助开通时填写的档案。</p></div>
        <div class="ko-panel-actions"><t-button theme="primary" @click="router.push('/platform/campus/courses')">管理任教</t-button></div>
      </div>
      <t-table v-if="teachers.length" :data="teachers" :columns="teacherColumns" row-key="user_id" size="medium">
        <template #email="{row}"><span class="ko-mono">{{row.email}}</span></template>
        <template #teacher_no="{row}"><span class="ko-mono">{{row.teacher_no||'—'}}</span></template>
        <template #department_name="{row}">{{row.department_name||'—'}}</template>
        <template #active="{row}"><t-tag :theme="row.active?'success':'danger'" variant="light" size="small">{{row.active?'有效':'已停用'}}</t-tag></template>
        <template #seen_at="{row}">{{fmtDate(row.seen_at)}}</template>
      </t-table>
      <div v-else-if="!busy" class="ko-empty">
        <t-icon name="usergroup-add" size="34px" class="ko-empty-icon"/>
        <h3>还没有教师</h3>
        <p>生成教师邀请码让教师自助开通;教师开通后即出现在这里,并可在「课程」中分配任教。</p>
      </div>
    </section>

    <section class="ko-panel">
      <div class="ko-panel-head">
        <div><h2 class="ko-panel-title">生成教师邀请码</h2><p class="ko-panel-sub">教师凭码开通账号，填写工号、姓名、院系、手机号与密码;开通后获得教师身份，可用工号登录。邀请码明文只展示一次。</p></div>
      </div>
      <div class="ko-invite-form">
        <div class="ko-field"><span class="ko-field-label">限定院系（可选）</span><t-select v-model="inviteForm.department_id" :options="teacherOptions" clearable placeholder="不限院系" style="min-width:200px"/></div>
        <div class="ko-field"><span class="ko-field-label">有效期</span><t-select v-model="inviteForm.valid_days" :options="dayOptions" style="width:140px"/></div>
        <div class="ko-field"><span class="ko-field-label">人数上限</span><t-input-number v-model="inviteForm.max_uses" :min="1" :max="1000" theme="normal" style="width:140px"/></div>
        <div class="ko-field"><t-button theme="primary" :loading="generating" @click="generate">生成教师邀请码</t-button></div>
      </div>
    </section>

    <section class="ko-panel">
      <div class="ko-panel-head">
        <div><h2 class="ko-panel-title">教师邀请记录</h2><p class="ko-panel-sub">本校教务生成的全部教师邀请码;已撤销、已过期或已用尽的邀请码无法再开通。</p></div>
      </div>
      <t-table v-if="teacherInvites.length" :data="teacherInvites" :columns="inviteColumns" row-key="id" size="medium">
        <template #created_at="{row}">{{fmtDate(row.created_at)}}</template>
        <template #department_name="{row}">{{row.department_name||'不限院系'}}</template>
        <template #uses="{row}"><span class="ko-num">{{row.uses}}</span></template>
        <template #max_uses="{row}"><span class="ko-num">{{row.max_uses}}</span></template>
        <template #remaining="{row}"><span class="ko-num">{{Math.max(0,row.max_uses-row.uses)}}</span></template>
        <template #expires_at="{row}">{{fmtDate(row.expires_at)}}</template>
        <template #status="{row}"><t-tag :theme="inviteStatus(row).theme" variant="light" size="small">{{inviteStatus(row).label}}</t-tag></template>
      </t-table>
      <div v-else-if="!busy" class="ko-empty">
        <t-icon name="usergroup-add" size="34px" class="ko-empty-icon"/>
        <h3>还没有教师邀请码</h3>
        <p>生成教师邀请码后，把链接发给教师，教师凭码自助开通教师账号。</p>
      </div>
    </section>
  </template>

  <t-dialog v-model:visible="tokenDialog" header="教师邀请码已生成" width="480px" :footer="false" :close-on-overlay-click="false">
    <p class="ko-notice-red" role="alert"><t-icon name="error-circle"/><span>明文只展示这一次，关闭后无法再查看。请立即复制并交给教师。</span></p>
    <div class="ko-token-box"><p class="ko-token">{{created?.token}}</p></div>
    <p class="ko-stats-line" style="margin-bottom:16px">开通链接:{{fullLink(created?.join_path||'')}}<br>有效期至 {{created?fmtDate(created.expires_at):'—'}} · 人数上限 <span class="ko-num">{{inviteForm.max_uses}}</span> · 限定院系:{{created?.department_id?deps.find(d=>d.id===created.department_id)?.name||created.department_id:'不限'}}</p>
    <div class="ko-form-actions"><t-button variant="outline" theme="primary" @click="tokenDialog=false">关闭</t-button><t-button variant="outline" @click="copyText(created?.token||'','邀请码已复制')"><template #icon><t-icon name="copy"/></template>复制邀请码</t-button><t-button theme="primary" @click="copyText(fullLink(created?.join_path||''),'开通链接已复制')"><template #icon><t-icon name="link"/></template>复制开通链接</t-button></div>
  </t-dialog>
</div>
</template>
<style src="./teaching-org.css"></style>
<style scoped>
.ko-page :deep(.t-table td.ko-cell-num){text-align:right}
.ko-page :deep(.t-table th.ko-cell-num){text-align:right}
</style>
