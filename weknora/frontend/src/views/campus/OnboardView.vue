<script setup lang="ts">
import {ref,computed,onMounted} from 'vue'
import {useRoute} from 'vue-router'
import {MessagePlugin} from 'tdesign-vue-next'
import {onboardAPI,type OnboardPreview,type OnboardResult} from '@/api/campus/onboard'

const route=useRoute()
const invite=ref(String(route.query.invite||''))
const enteredInvite=ref('')
const hasInvite=computed(()=>!!invite.value)
const preview=ref<OnboardPreview|null>(null)
const loading=ref(true)
const error=ref('')
const busy=ref(false)
const done=ref<OnboardResult|null>(null)

const form=ref({real_name:'',no:'',class_id:'',department_id:'',phone:'',password:'',confirm:''})

const isTeacher=computed(()=>preview.value?.type==='teacher')
const isCourse=computed(()=>preview.value?.type==='course')
const title=computed(()=>isTeacher.value?'教师身份开通':isCourse.value?'加入课程 · 学生身份开通':'学生身份开通')
const accountLabel=computed(()=>isTeacher.value?'工号':'学号')
const statusText:Record<string,string>={
  valid:'邀请有效,填写下方信息即可开通账号',
  expired:'邀请已过期,请联系发码教师或教务重新生成',
  revoked:'邀请已被撤销,请联系发码教师或教务',
  exhausted:'邀请使用次数已达上限,请联系发码教师或教务重新生成',
}
const statusBlocked=computed(()=>!!preview.value&&preview.value.status!=='valid')

const noPattern=/^[A-Za-z0-9][A-Za-z0-9._-]{1,39}$/
const phonePattern=/^1\d{10}$/
const passwordPattern=/^(?=.*[A-Za-z])(?=.*\d)[A-Za-z\d\S]{8,32}$/

function message(e:any){return e?.response?.data?.message||e?.message||'操作未完成，请重试'}
function validate():string{
  const v=form.value
  if(!v.real_name.trim())return '请填写姓名'
  if(!noPattern.test(v.no.trim()))return `${accountLabel.value}须为 2–40 位字母或数字(可含 . _ -)`
  if(isTeacher.value){
    if(preview.value?.departments?.length&&!v.department_id)return '请选择院系'
  }else if(preview.value?.type==='department'&&!v.class_id){
    return '请选择班级'
  }
  if(!phonePattern.test(v.phone))return '手机号须为 11 位数字'
  if(!passwordPattern.test(v.password))return '密码须为 8–32 位,且同时包含字母和数字'
  if(v.password!==v.confirm)return '两次输入的密码不一致'
  return ''
}
async function load(){
  if(!invite.value){loading.value=false;return}
  loading.value=true;error.value=''
  try{
    preview.value=await onboardAPI.preview(invite.value)
    // 教师邀请限定院系时预选;未登录页面以邀请类型为表单模式权威(URL role 仅作兜底提示)
    if(preview.value.type==='teacher'&&preview.value.department_id)form.value.department_id=preview.value.department_id
  }catch(e){error.value=message(e)}finally{loading.value=false}
}
async function submit(){
  const bad=validate()
  if(bad){MessagePlugin.warning(bad);return}
  busy.value=true;error.value=''
  try{
    const payload:any={token:invite.value,real_name:form.value.real_name.trim(),phone:form.value.phone,password:form.value.password}
    if(isTeacher.value){payload.teacher_no=form.value.no.trim();if(form.value.department_id)payload.department_id=form.value.department_id}
    else{payload.student_no=form.value.no.trim();if(form.value.class_id)payload.class_id=form.value.class_id}
    done.value=await onboardAPI.onboard(payload)
  }catch(e){error.value=message(e)}finally{busy.value=false}
}
function enterInvite(){
  const v=enteredInvite.value.trim()
  if(!v){MessagePlugin.warning('请粘贴邀请码');return}
  invite.value=v
  load()
}
onMounted(load)
</script>
<template>
<div class="onboard-page">
  <section class="onboard-story" aria-hidden="true">
    <a class="onboard-brand" href="/login"><img src="/xtit/wordmark.png" alt="湘潭理工学院"></a>
    <div class="onboard-intro">
      <p class="onboard-school">湘潭理工学院 · 知序</p>
      <h1>一处教学空间,<br>连接每一次成长。</h1>
      <p class="onboard-description">凭邀请码开通你的校园账号,<br>无需预先注册,一步进入教学空间。</p>
      <div class="onboard-arch">
        <img src="/xtit/emblem.png" alt="">
        <span>知序</span>
        <small>学习有迹,教学有序</small>
      </div>
      <p class="onboard-note">账号开通后,使用{{accountLabel}}或内部邮箱登录</p>
    </div>
    <footer>KnowOrder 教学与学习空间</footer>
  </section>
  <section class="onboard-access">
    <a class="onboard-about" href="/login">已有账号?返回登录</a>
    <div class="onboard-card">
      <template v-if="!hasInvite">
        <span class="onboard-eyebrow">INVITE</span>
        <h2>输入邀请码</h2>
        <p class="onboard-hint">粘贴教务或教师发给你的邀请码,即可开通校园账号。</p>
        <t-input v-model="enteredInvite" placeholder="粘贴邀请码" size="large" clearable @enter="enterInvite"/>
        <div class="onboard-actions"><t-button theme="primary" block :disabled="!enteredInvite.trim()" @click="enterInvite">查看邀请并开通</t-button></div>
        <div class="onboard-secondary"><a href="/login">返回登录</a></div>
      </template>
      <template v-else-if="loading">
        <p class="onboard-loading">正在读取邀请信息…</p>
      </template>
      <template v-else-if="error&&!preview">
        <span class="onboard-eyebrow">INVITE</span>
        <h2>邀请不可用</h2>
        <p class="onboard-hint">{{error}}</p>
        <t-button theme="primary" block @click="load">重试</t-button>
        <div class="onboard-secondary"><a href="/login">返回登录</a></div>
      </template>
      <template v-else-if="statusBlocked">
        <span class="onboard-eyebrow">INVITE</span>
        <h2>邀请不可用</h2>
        <p class="onboard-hint">{{statusText[preview!.status]}}</p>
        <t-button theme="primary" block @click="()=>{location.href='/login'}">返回登录</t-button>
      </template>
      <template v-else-if="done">
        <span class="onboard-eyebrow">ACCOUNT READY</span>
        <h2>账号已开通</h2>
        <p class="onboard-hint">你的登录{{accountLabel}}:<strong>{{done.username}}</strong><br>内部邮箱:{{done.email}}</p>
        <p class="onboard-hint">现在即可用「{{accountLabel}}或邮箱 + 你设置的密码」登录教学空间。</p>
        <t-button theme="primary" block @click="()=>{location.href='/login'}">用{{accountLabel}}登录</t-button>
      </template>
      <template v-else>
        <span class="onboard-eyebrow">{{isTeacher?'TEACHER ONBOARDING':isCourse?'COURSE ENROLLMENT':'STUDENT ONBOARDING'}}</span>
        <h2>{{title}}</h2>
        <p class="onboard-hint">{{preview?.school_name}}<template v-if="preview?.course_name"> · {{preview.course_name}}</template><template v-if="preview?.department_name"> · {{preview.department_name}}</template></p>
        <p v-if="error" class="onboard-error" role="alert">{{error}}</p>
        <form class="onboard-form" @submit.prevent="submit">
          <div class="onboard-field"><label for="real_name">姓名</label><input id="real_name" v-model="form.real_name" required maxlength="80" autocomplete="name" placeholder="真实姓名"></div>
          <div class="onboard-field"><label for="no">{{accountLabel}}</label><input id="no" v-model="form.no" required maxlength="40" autocomplete="off" :placeholder="'输入'+accountLabel"></div>
          <div v-if="!isTeacher&&preview?.type==='department'" class="onboard-field">
            <label for="class_id">班级</label>
            <t-select id="class_id" v-model="form.class_id" placeholder="选择要加入的班级" :options="(preview?.classes||[]).map(c=>({label:c.name,value:c.id}))"/>
          </div>
          <div v-if="isTeacher&&preview?.departments?.length" class="onboard-field">
            <label for="department_id">院系</label>
            <t-select id="department_id" v-model="form.department_id" placeholder="选择所属院系" :options="preview.departments.map(d=>({label:d.name,value:d.id}))"/>
          </div>
          <div class="onboard-field"><label for="phone">手机号</label><input id="phone" v-model="form.phone" required maxlength="11" inputmode="numeric" autocomplete="tel" placeholder="11 位手机号"></div>
          <div class="onboard-field"><label for="password">密码</label><input id="password" v-model="form.password" type="password" required minlength="8" maxlength="32" autocomplete="new-password" placeholder="8–32 位,含字母和数字"></div>
          <div class="onboard-field"><label for="confirm">确认密码</label><input id="confirm" v-model="form.confirm" type="password" required minlength="8" maxlength="32" autocomplete="new-password" placeholder="再次输入密码"></div>
          <t-button theme="primary" block type="submit" :loading="busy" class="onboard-submit">开通账号</t-button>
        </form>
        <p class="onboard-agreement">提交即表示你同意学校对账号信息的管理;密码仅用于本次开户,平台不保存明文。</p>
      </template>
    </div>
    <footer>湘潭理工学院 · KnowOrder</footer>
  </section>
</div>
</template>
<style scoped>
.onboard-page{min-height:100dvh;display:grid;grid-template-columns:52% 48%;background:var(--ko-bg-page);color:var(--ko-text-primary);font-family:var(--ko-font-sans)}
.onboard-page *,.onboard-page *::before,.onboard-page *::after{box-sizing:border-box}
.onboard-story{background:#e7edf3;padding:36px clamp(35px,6vw,95px);display:flex;flex-direction:column}
.onboard-brand img{width:230px;max-width:100%;filter:grayscale(1);opacity:.85}
.onboard-intro{margin:auto 0;padding:45px 0}
.onboard-school{color:#61778d;font-size:14px;margin-bottom:24px}
.onboard-intro h1{font:600 clamp(32px,3.4vw,50px)/1.5 var(--ko-font-serif);letter-spacing:1px;color:#213c56;margin:0 0 24px}
.onboard-description{color:#657b90;font-size:15px;line-height:2}
.onboard-arch{height:200px;width:260px;border:1px solid #b7c6d5;border-radius:150px 150px 0 0;position:relative;display:flex;align-items:center;justify-content:center;flex-direction:column;margin:36px 0 28px}
.onboard-arch:before{content:"";position:absolute;inset:10px;border:1px solid #c4d0dd;border-radius:140px 140px 0 0}
.onboard-arch img{width:56px;filter:grayscale(1);opacity:.62}
.onboard-arch span{font:28px var(--ko-font-serif);letter-spacing:12px;margin:10px 0 6px 12px}
.onboard-arch small{font-size:11px;color:#698096;letter-spacing:2px}
.onboard-note{font-size:12px;color:#657b90}
.onboard-story footer{font-size:11px;color:#8799ac}
.onboard-access{padding:36px clamp(28px,5vw,80px);display:flex;flex-direction:column}
.onboard-about{align-self:flex-end;font-size:12px;color:#75879a;text-decoration:none}
.onboard-about:hover{color:var(--ko-red-7)}
.onboard-card{width:100%;max-width:420px;margin:auto;background:var(--ko-bg-panel);border:1px solid var(--ko-line);border-radius:var(--ko-radius-card);padding:34px 34px 30px;box-shadow:0 8px 28px rgba(33,55,78,.07)}
.onboard-eyebrow{font-size:12px;letter-spacing:2px;color:#8d4c51}
.onboard-card h2{font-size:26px;font-weight:600;margin:8px 0 6px;color:var(--ko-text-primary)}
.onboard-hint{font-size:13px;color:var(--ko-text-secondary);margin:0 0 20px;line-height:1.7}
.onboard-hint strong{color:var(--ko-text-primary)}
.onboard-loading{text-align:center;color:var(--ko-text-secondary);padding:40px 0;margin:0}
.onboard-error{border:1px solid var(--ko-error-line);background:var(--ko-error-bg);color:var(--ko-error-text);border-radius:var(--ko-radius-control);font-size:13px;padding:10px 12px;margin:0 0 14px}
.onboard-form{display:flex;flex-direction:column}
.onboard-field{margin-bottom:16px}
.onboard-field label{display:block;font-size:13px;font-weight:500;color:var(--ko-text-secondary);margin-bottom:8px}
.onboard-field input{width:100%;border:1px solid var(--ko-line);border-radius:var(--ko-radius-control);padding:11px 13px;color:var(--ko-text-primary);background:var(--ko-bg-panel);font:inherit;font-size:14px;min-height:44px}
.onboard-field input:focus{outline:2px solid rgba(172,39,42,.15);border-color:var(--ko-red-7)}
.onboard-field :deep(.t-select){width:100%}
.onboard-submit{margin-top:6px}
.onboard-agreement{font-size:11px;color:var(--ko-text-tertiary,#8795a5);line-height:1.7;margin:16px 0 0}
.onboard-secondary{margin-top:16px;text-align:center;font-size:12px}
.onboard-secondary a{color:#8f373b}
.onboard-access footer{text-align:center;font-size:11px;color:#8a99a8;margin-top:24px}
@media(max-width:760px){
  .onboard-page{grid-template-columns:1fr}
  .onboard-story{padding:24px 26px 8px;background:var(--ko-bg-page)}
  .onboard-brand img{width:195px}
  .onboard-intro{padding:24px 0 0}
  .onboard-school{font-size:12px;margin:0 0 12px}
  .onboard-intro h1{font-size:29px;line-height:1.5;margin-bottom:12px}
  .onboard-description{font-size:13px;margin:0}
  .onboard-arch,.onboard-note,.onboard-story footer{display:none}
  .onboard-access{padding:16px 22px 28px}
  .onboard-card{max-width:480px;padding:26px 22px 22px}
}
</style>
