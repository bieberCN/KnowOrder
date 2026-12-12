<script setup lang="ts">
import {ref,computed,onMounted,watch} from 'vue'
import {useRouter} from 'vue-router'
import {MessagePlugin} from 'tdesign-vue-next'
import {useCampusStore} from '@/stores/campus'
import {campusAPI as api,type CampusDepartment,type CampusMajor} from '@/api/campus'

const campus=useCampusStore(),router=useRouter()
const deps=ref<CampusDepartment[]>([])
const majors=ref<CampusMajor[]>([])
const selectedId=ref('')
const busy=ref(false),submitting=ref(false),error=ref(''),ready=ref(false)
const deptDialog=ref(false),majorDialog=ref(false)
const deptForm=ref({name:'',code:''}),majorForm=ref({name:'',code:''})
const selected=computed(()=>deps.value.find(d=>d.id===selectedId.value)||null)
const isAcademic=computed(()=>campus.availablePortals.includes('academic'))
const errMsg=(e:any)=>e?.response?.data?.message||e?.message||'操作失败，请稍后重试'
const deptRules={name:[{required:true,message:'请填写院系名称',trigger:'blur'}],code:[{required:true,message:'请填写院系编码',trigger:'blur'}]}
const majorRules={name:[{required:true,message:'请填写专业名称',trigger:'blur'}],code:[{required:true,message:'请填写专业编码',trigger:'blur'}]}
const majorColumns=[
  {colKey:'name',title:'专业名称',ellipsis:true},
  {colKey:'code',title:'编码',width:180,className:'ko-cell-mono'},
]
async function run(fn:()=>Promise<void>){if(busy.value)return;busy.value=true;error.value='';try{await fn()}catch(e){error.value=errMsg(e)}finally{busy.value=false}}
async function load(){
  const d=await api.departments(campus.schoolId)
  deps.value=d
  if(selectedId.value&&!deps.value.some(x=>x.id===selectedId.value))selectedId.value=deps.value[0]?.id||''
  if(!selectedId.value)selectedId.value=deps.value[0]?.id||''
  majors.value=selectedId.value?await api.majors(campus.schoolId,selectedId.value):[]
  ready.value=true
}
async function select(id:string){if(id===selectedId.value)return;selectedId.value=id;await run(async()=>{majors.value=await api.majors(campus.schoolId,id)})}
function openDeptDialog(){deptForm.value={name:'',code:''};deptDialog.value=true}
function openMajorDialog(){majorForm.value={name:'',code:''};majorDialog.value=true}
async function submitDept(ctx:any){if(ctx.validateResult!==true)return;submitting.value=true;try{const d=await api.createDepartment({school_id:campus.schoolId,name:deptForm.value.name.trim(),code:deptForm.value.code.trim()});MessagePlugin.success('院系已创建');deptDialog.value=false;await load();selectedId.value=d.id;await run(async()=>{majors.value=await api.majors(campus.schoolId,d.id)})}catch(e){MessagePlugin.error(errMsg(e))}finally{submitting.value=false}}
async function submitMajor(ctx:any){if(ctx.validateResult!==true||!selected.value)return;submitting.value=true;try{await api.createMajor({school_id:campus.schoolId,department_id:selected.value.id,name:majorForm.value.name.trim(),code:majorForm.value.code.trim()});MessagePlugin.success('专业已创建');majorDialog.value=false;await load()}catch(e){MessagePlugin.error(errMsg(e))}finally{submitting.value=false}}
async function boot(){try{await campus.load()}catch{return}if(isAcademic.value)await run(load)}
onMounted(boot)
watch(()=>campus.schoolId,(n,o)=>{if(n&&n!==o&&isAcademic.value)void run(load)})
</script>
<template>
<div class="ko-page" :aria-busy="busy">
  <header class="ko-header"><h1>院系与专业</h1><p>先建立院系，再在院系下设置专业；专业与班级是课程、排课与邀请注册的归属层级。</p></header>

  <div v-if="error||campus.error" class="ko-error-bar" role="alert"><span>{{error||campus.error}}</span><span class="ko-error-actions"><t-button theme="danger" variant="text" :disabled="busy" @click="boot">重试</t-button></span></div>

  <section v-if="!campus.loaded||(!ready&&!error)" class="ko-panel ko-table-empty">正在加载院系数据…</section>
  <section v-else-if="!isAcademic" class="ko-panel">
    <div class="ko-empty">
      <t-icon name="lock-on" size="34px" class="ko-empty-icon"/>
      <h3>此模块仅教务可见</h3>
      <p>「教学组织」只对教务身份开放。当前账号没有教务权限，页面不渲染任何管理控件。</p>
      <div class="ko-empty-actions"><t-button variant="outline" theme="primary" @click="router.push('/platform/campus')">返回校园工作台</t-button></div>
    </div>
  </section>
  <div v-else-if="ready" class="ko-dept-grid">
    <section class="ko-panel ko-dept-panel">
      <div class="ko-dept-panel-head"><h2 class="ko-panel-title">院系</h2><span class="ko-count ko-num">{{deps.length}} 个</span></div>
      <div class="ko-dept-list">
        <button v-for="d in deps" :key="d.id" class="ko-dept-item" :class="{'is-selected':selectedId===d.id}" @click="select(d.id)">
          <span class="ko-dept-name">{{d.name}} <span class="ko-dept-code">{{d.code}}</span></span>
          <span class="ko-dept-counts">专业 <span class="ko-num">{{d.major_count}}</span> · 班级 <span class="ko-num">{{d.class_count}}</span></span>
        </button>
        <div v-if="!deps.length&&!busy" class="ko-empty">
          <t-icon name="building" size="34px" class="ko-empty-icon"/>
          <h3>还没有院系</h3>
          <p>建立第一个院系后，才能在其下设置专业，并为该院系生成学生邀请码。</p>
          <div class="ko-empty-actions"><t-button theme="primary" :disabled="busy" @click="openDeptDialog">建第一个院系</t-button></div>
        </div>
      </div>
      <div v-if="deps.length" class="ko-dept-footer"><t-button variant="text" theme="primary" :disabled="busy" @click="openDeptDialog"><template #icon><t-icon name="add"/></template>新建院系</t-button></div>
    </section>

    <section class="ko-panel">
      <template v-if="selected">
        <div class="ko-panel-head">
          <div><h2 class="ko-panel-title">{{selected.name}}</h2><p class="ko-stats-line">专业 <span class="ko-num">{{selected.major_count}}</span> · 班级 <span class="ko-num">{{selected.class_count}}</span></p></div>
          <div class="ko-panel-actions"><t-button theme="primary" :loading="busy" @click="openMajorDialog">新建专业</t-button></div>
        </div>
        <t-table v-if="majors.length" :data="majors" :columns="majorColumns" row-key="id" size="medium"/>
        <div v-else-if="!busy" class="ko-table-empty">该院系还没有专业。点击「新建专业」，专业是班级与课程的归属层级。</div>
      </template>
      <div v-else-if="!busy" class="ko-empty">
        <t-icon name="usergroup" size="34px" class="ko-empty-icon"/>
        <h3>选择左侧院系</h3>
        <p>在左侧选择院系后，这里显示该院系的专业列表。</p>
      </div>
    </section>
  </div>

  <t-dialog v-model:visible="deptDialog" header="新建院系" width="440px" :footer="false" :close-on-overlay-click="false" destroy-on-close>
    <t-form ref="deptFormRef" :data="deptForm" :rules="deptRules" label-align="top" @submit="submitDept">
      <t-form-item label="院系名称" name="name"><t-input v-model="deptForm.name" placeholder="例如：计算机学院" :maxlength="100"/></t-form-item>
      <t-form-item label="院系编码" name="code"><t-input v-model="deptForm.code" placeholder="例如：CS" :maxlength="32" style="font-family:var(--ko-font-mono)"/></t-form-item>
      <div class="ko-form-actions"><t-button variant="outline" theme="primary" @click="deptDialog=false">取消</t-button><t-button theme="primary" type="submit" :loading="submitting">创建</t-button></div>
    </t-form>
  </t-dialog>

  <t-dialog v-model:visible="majorDialog" header="新建专业" width="440px" :footer="false" :close-on-overlay-click="false" destroy-on-close>
    <p class="ko-form-hint" style="margin:0 0 16px">所属院系：{{selected?.name}}</p>
    <t-form ref="majorFormRef" :data="majorForm" :rules="majorRules" label-align="top" @submit="submitMajor">
      <t-form-item label="专业名称" name="name"><t-input v-model="majorForm.name" placeholder="例如：计算机科学与技术" :maxlength="100"/></t-form-item>
      <t-form-item label="专业编码" name="code"><t-input v-model="majorForm.code" placeholder="例如：CS2601" :maxlength="32" style="font-family:var(--ko-font-mono)"/></t-form-item>
      <div class="ko-form-actions"><t-button variant="outline" theme="primary" @click="majorDialog=false">取消</t-button><t-button theme="primary" type="submit" :loading="submitting">创建</t-button></div>
    </t-form>
  </t-dialog>
</div>
</template>
<style src="./teaching-org.css"></style>
<style scoped>
.ko-dept-grid{display:grid;grid-template-columns:280px minmax(0,1fr);gap:20px;align-items:start}
.ko-dept-panel{padding:16px 0 16px;display:flex;flex-direction:column;max-height:calc(100vh - 200px);overflow:auto}
.ko-dept-panel-head{display:flex;align-items:baseline;justify-content:space-between;gap:12px;padding:0 16px 12px;border-bottom:1px solid var(--ko-line-soft)}
.ko-dept-panel-head .ko-count{font-size:12px;color:var(--ko-text-secondary)}
.ko-dept-panel .ko-dept-footer{padding:10px 16px 0}
@media (max-width:1180px){.ko-dept-grid{grid-template-columns:240px minmax(0,1fr)}}
@media (max-width:760px){.ko-dept-grid{grid-template-columns:1fr}.ko-dept-panel{max-height:none}}
</style>
