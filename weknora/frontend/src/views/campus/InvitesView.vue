<script setup lang="ts">
import {ref,computed,onMounted,watch} from 'vue'
import {useRouter} from 'vue-router'
import {MessagePlugin} from 'tdesign-vue-next'
import {useCampusStore} from '@/stores/campus'
import {campusAPI as api,type CampusClass,type CampusDepartment,type DepartmentInvite,type DepartmentInviteCreated} from '@/api/campus'

const campus=useCampusStore(),router=useRouter()
const deps=ref<CampusDepartment[]>([])
const classes=ref<CampusClass[]>([])
const invites=ref<DepartmentInvite[]>([])
const selectedDepId=ref('')
const busy=ref(false),generating=ref(false),error=ref(''),ready=ref(false)
const tokenDialog=ref(false)
const created=ref<DepartmentInviteCreated|null>(null)
const inviteForm=ref({valid_days:7,max_uses:40,class_ids:[] as string[]})
const isAcademic=computed(()=>campus.availablePortals.includes('academic'))
const errMsg=(e:any)=>e?.response?.data?.message||e?.message||'操作失败，请稍后重试'
const deptOptions=computed(()=>deps.value.map(d=>({label:`${d.name}（${d.code}）`,value:d.id})))
const classOptions=computed(()=>classes.value.map(c=>({label:`${c.name} · ${c.admission_year}级`,value:c.id})))
const dayOptions=[1,3,7,14,30].map(d=>({label:`${d} 天`,value:d}))
const fmtDate=(s:string)=>new Date(s).toLocaleString('zh-CN',{hour12:false})
function inviteStatus(i:DepartmentInvite):{label:string;theme:'success'|'warning'|'danger'|'default'}{
  if(i.revoked)return {label:'已撤销',theme:'danger'}
  if(new Date(i.expires_at).getTime()<Date.now())return {label:'已过期',theme:'default'}
  if(i.uses>=i.max_uses)return {label:'已用尽',theme:'warning'}
  return {label:'有效',theme:'success'}
}
function rangeLabel(ids:string[]):string{return ids&&ids.length?ids.map(id=>classes.value.find(c=>c.id===id)?.name||id).join('、'):'不限'}
const inviteColumns=[
  {colKey:'created_at',title:'生成时间',width:170},
  {colKey:'class_ids',title:'班级范围',ellipsis:true},
  {colKey:'uses',title:'已用',width:64,align:'right',className:'ko-cell-num'},
  {colKey:'max_uses',title:'上限',width:64,align:'right',className:'ko-cell-num'},
  {colKey:'remaining',title:'剩余',width:64,align:'right',className:'ko-cell-num'},
  {colKey:'expires_at',title:'有效期至',width:170},
  {colKey:'status',title:'状态',width:88},
]
async function run(fn:()=>Promise<void>){if(busy.value)return;busy.value=true;error.value='';try{await fn()}catch(e){error.value=errMsg(e)}finally{busy.value=false}}
async function load(){const [ds,cs]=await Promise.all([api.departments(campus.schoolId),api.classes(campus.schoolId)]);deps.value=ds;classes.value=cs;if(!selectedDepId.value)selectedDepId.value=ds[0]?.id||'';invites.value=selectedDepId.value?await api.departmentInvites(selectedDepId.value):[];ready.value=true}
async function onDepChange(){if(!selectedDepId.value){invites.value=[];return}await run(async()=>{invites.value=await api.departmentInvites(selectedDepId.value)})}
async function generate(){if(!selectedDepId.value){MessagePlugin.error('请先选择院系');return}generating.value=true;try{created.value=await api.createDepartmentInvite(selectedDepId.value,{class_ids:inviteForm.value.class_ids||[],valid_days:inviteForm.value.valid_days,max_uses:inviteForm.value.max_uses});tokenDialog.value=true;invites.value=await api.departmentInvites(selectedDepId.value);MessagePlugin.success('邀请码已生成')}catch(e){MessagePlugin.error(errMsg(e))}finally{generating.value=false}}
async function copyToken(){if(!created.value)return;try{await navigator.clipboard.writeText(created.value.token);MessagePlugin.success('邀请码已复制')}catch{const ta=document.createElement('textarea');ta.value=created.value.token;document.body.appendChild(ta);ta.select();try{document.execCommand('copy');MessagePlugin.success('邀请码已复制')}catch{MessagePlugin.error('复制失败，请手动选择复制')}finally{document.body.removeChild(ta)}}}
async function boot(){try{await campus.load()}catch{return}if(isAcademic.value)await run(load)}
onMounted(boot)
watch(()=>campus.schoolId,(n,o)=>{if(n&&n!==o&&isAcademic.value)void run(load)})
</script>
<template>
<div class="ko-page" :aria-busy="busy">
  <header class="ko-header"><h1>邀请中心</h1><p>学生凭院系邀请码注册并选择班级。邀请码明文只在生成时展示一次，请立即复制。</p></header>

  <div v-if="error||campus.error" class="ko-error-bar" role="alert"><span>{{error||campus.error}}</span><span class="ko-error-actions"><t-button theme="danger" variant="text" :disabled="busy" @click="boot">重试</t-button></span></div>

  <section v-if="!campus.loaded||(!ready&&!error)" class="ko-panel ko-table-empty">正在加载邀请数据…</section>
  <section v-else-if="!isAcademic" class="ko-panel">
    <div class="ko-empty">
      <t-icon name="lock-on" size="34px" class="ko-empty-icon"/>
      <h3>此模块仅教务可见</h3>
      <p>「教学组织」只对教务身份开放。当前账号没有教务权限，页面不渲染任何管理控件。</p>
      <div class="ko-empty-actions"><t-button variant="outline" theme="primary" @click="router.push('/platform/campus')">返回校园工作台</t-button></div>
    </div>
  </section>
  <template v-else-if="ready">
    <section v-if="!deps.length&&!busy" class="ko-panel">
      <div class="ko-empty">
        <t-icon name="user-add" size="34px" class="ko-empty-icon"/>
        <h3>还没有院系</h3>
        <p>邀请码按院系生成。请先在「院系与专业」中建立第一个院系，再回到这里生成学生邀请码。</p>
        <div class="ko-empty-actions"><t-button variant="outline" theme="primary" @click="router.push('/platform/campus/departments')">前往院系与专业</t-button></div>
      </div>
    </section>
    <template v-else>
      <section class="ko-panel">
        <div class="ko-panel-head">
          <div><h2 class="ko-panel-title">生成邀请码</h2><p class="ko-panel-sub">每个院系可生成多个邀请码；学生凭码注册，注册时选择班级并填写学号。</p></div>
        </div>
        <div class="ko-invite-form">
          <div class="ko-field"><span class="ko-field-label">所属院系</span><t-select v-model="selectedDepId" :options="deptOptions" placeholder="选择院系" style="min-width:220px" @change="onDepChange"/></div>
          <div class="ko-field"><span class="ko-field-label">有效期</span><t-select v-model="inviteForm.valid_days" :options="dayOptions" style="width:140px"/></div>
          <div class="ko-field"><span class="ko-field-label">人数上限</span><t-input-number v-model="inviteForm.max_uses" :min="1" :max="1000" theme="normal" style="width:140px"/></div>
          <div class="ko-field ko-field--classes"><span class="ko-field-label">班级范围（可选）</span><t-select v-model="inviteForm.class_ids" :options="classOptions" multiple clearable placeholder="不限班级" :disabled="!classes.length"/></div>
          <div class="ko-field"><t-button theme="primary" :loading="generating" :disabled="!selectedDepId" @click="generate">生成邀请码</t-button></div>
        </div>
        <p v-if="!classes.length" class="ko-form-hint" style="margin-top:12px">还没有班级。不限制班级范围时，学生注册时仍须选择已存在的班级，建议先到「班级」页建立班级。</p>
      </section>

      <section class="ko-panel">
        <div class="ko-panel-head">
          <div><h2 class="ko-panel-title">邀请码记录</h2><p class="ko-panel-sub">所选院系生成的全部邀请码；已撤销、已过期或已用尽的邀请码无法再注册。</p></div>
        </div>
        <t-table v-if="invites.length" :data="invites" :columns="inviteColumns" row-key="id" size="medium">
          <template #created_at="{row}">{{fmtDate(row.created_at)}}</template>
          <template #class_ids="{row}">{{rangeLabel(row.class_ids)}}</template>
          <template #uses="{row}"><span class="ko-num">{{row.uses}}</span></template>
          <template #max_uses="{row}"><span class="ko-num">{{row.max_uses}}</span></template>
          <template #remaining="{row}"><span class="ko-num">{{Math.max(0,row.max_uses-row.uses)}}</span></template>
          <template #expires_at="{row}">{{fmtDate(row.expires_at)}}</template>
          <template #status="{row}"><t-tag :theme="inviteStatus(row).theme" variant="light" size="small">{{inviteStatus(row).label}}</t-tag></template>
        </t-table>
        <div v-else-if="!busy" class="ko-empty">
          <t-icon name="user-add" size="34px" class="ko-empty-icon"/>
          <h3>该院系还没有邀请码</h3>
          <p>在上方设置有效期与人数上限，点击「生成邀请码」后，这里显示该院系的全部邀请码记录。</p>
        </div>
      </section>
    </template>
  </template>

  <t-dialog v-model:visible="tokenDialog" header="邀请码已生成" width="480px" :footer="false" :close-on-overlay-click="false">
    <p class="ko-notice-red" role="alert"><t-icon name="error-circle"/><span>明文只展示这一次，关闭后无法再查看。请立即复制并交给学生。</span></p>
    <div class="ko-token-box"><p class="ko-token">{{created?.token}}</p></div>
    <p class="ko-stats-line" style="margin-bottom:16px">有效期至 {{created?fmtDate(created.expires_at):'—'}} · 人数上限 <span class="ko-num">{{inviteForm.max_uses}}</span> · 班级范围：{{created?rangeLabel(created.class_ids):'—'}}</p>
    <div class="ko-form-actions"><t-button variant="outline" theme="primary" @click="tokenDialog=false">关闭</t-button><t-button theme="primary" @click="copyToken"><template #icon><t-icon name="copy"/></template>复制邀请码</t-button></div>
  </t-dialog>
</div>
</template>
<style src="./teaching-org.css"></style>
<style scoped>
.ko-page :deep(.t-table td.ko-cell-num){text-align:right}
.ko-page :deep(.t-table th.ko-cell-num){text-align:right}
</style>
