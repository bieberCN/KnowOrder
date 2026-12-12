<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { studentAPI, isNotReady, type ThesisTopic } from '@/api/campus/student'
import StudentNav from '@/components/campus/StudentNav.vue'

const campus = useCampusStore()
const router = useRouter()
const busy = ref(false)
const error = ref('')
const notice = ref('')
const topics = ref<ThesisTopic[]>([])
const ready = ref(true)
const form = ref({ title: '', direction: '', abstract: '', supervisor_hint: '' })

const labels: Record<string, string> = { academic: '教务端', teacher: '教师端', student: '学生端' }
const directions = ['软件工程', '人工智能', '数据科学', '计算机系统', '网络与安全', '其他方向']
const statusLabel = (s?: string) => ({ draft: '草稿', submitted: '待审核', approved: '已通过', rejected: '未通过' }[s || ''] || s || '草稿')
const statusTheme = (s?: string) => ({ draft: 'default', submitted: 'warning', approved: 'success', rejected: 'danger' }[s || ''] || 'default')

function message(e: any) { return e?.message || e?.response?.data?.message || '操作未完成，请重试' }
async function run(fn: () => Promise<void>) {
  if (busy.value) return
  busy.value = true; error.value = ''
  try { await fn() } catch (e) { error.value = message(e) } finally { busy.value = false }
}

async function load() {
  await campus.load()
  const r = await studentAPI.thesisMine()
  if (isNotReady(r)) { ready.value = false; topics.value = [] } else { ready.value = true; topics.value = r || [] }
}

async function submit() {
  await run(async () => {
    const r = await studentAPI.submitThesis({ ...form.value })
    if (isNotReady(r)) {
      notice.value = '毕业设计模块后端部署中，提交暂不可用，请稍后再试'
      return
    }
    form.value = { title: '', direction: '', abstract: '', supervisor_hint: '' }
    notice.value = '选题已提交，等待指导教师确认'
    await load()
  })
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
        <h1>毕业设计</h1>
        <p>提交毕业设计选题，跟踪各阶段进度。</p>
      </div>
      <div class="campus-switch">
        <button v-for="p in campus.availablePortals" :key="p" :class="{ selected: campus.portal === p }" @click="switchPortal(p)">{{ labels[p] }}</button>
      </div>
    </header>

    <StudentNav active="thesis" />

    <div v-if="error || campus.error" class="campus-alert error" role="alert">{{ error || campus.error }} <button :disabled="busy" @click="run(load)">重试</button></div>
    <div v-if="notice" class="campus-alert" role="status">{{ notice }}</div>
    <p v-if="busy" class="campus-loading">正在处理…</p>

    <div v-if="!ready" class="not-ready banner"><span class="empty-mark">◈</span><div><h3>毕业设计模块后端部署中</h3><p>选题提交与进度查询接口尚未上线。表单内容可先准备好，接口上线后即可提交。</p></div></div>

    <section class="campus-panel">
      <div class="campus-section-title"><div><span class="campus-eyebrow">TOPIC SELECTION</span><h2 style="margin-top:10px">我的选题</h2></div></div>
      <div v-if="topics.length" class="thesis-list">
        <article v-for="(t, i) in topics" :key="t.id || i" class="thesis-card">
          <div class="thesis-head">
            <strong>{{ t.title || t.name || '未命名选题' }}</strong>
            <t-tag size="small" variant="light" :theme="statusTheme(t.status)">{{ statusLabel(t.status) }}</t-tag>
          </div>
          <p class="muted">{{ t.direction ? '方向：' + t.direction : '' }}</p>
          <p class="muted">
            当前阶段：{{ t.stage || '选题' }}<template v-if="t.advisor_name || t.supervisor"> · 指导教师：{{ t.advisor_name || t.supervisor }}</template>
          </p>
          <p v-if="t.updated_at || t.submitted_at" class="muted">更新于 {{ t.updated_at || t.submitted_at }}</p>
        </article>
      </div>
      <p v-else-if="ready" class="muted">尚未提交选题。请在下方填写选题后提交。</p>
      <p v-else class="muted">进度数据待模块上线后显示。</p>
    </section>

    <section class="campus-panel">
      <div class="campus-section-title"><div><h2>提交选题</h2><p class="muted">提交后由指导教师审核确认</p></div></div>
      <form class="campus-form thesis-form" @submit.prevent="submit">
        <label>选题题目<input v-model="form.title" required maxlength="150" placeholder="例如：基于深度学习的校园卡消费行为分析" :disabled="busy"></label>
        <label>研究方向<input v-model="form.direction" list="thesis-directions" maxlength="100" placeholder="选择或填写方向" :disabled="busy">
          <datalist id="thesis-directions"><option v-for="d in directions" :key="d">{{ d }}</option></datalist>
        </label>
        <label>选题摘要<textarea v-model="form.abstract" rows="4" maxlength="1000" placeholder="简述选题背景、目标与主要内容" :disabled="busy"></textarea></label>
        <label>期望指导教师（可选）<input v-model="form.supervisor_hint" maxlength="100" placeholder="教师姓名，仅作分配参考" :disabled="busy"></label>
        <button class="primary" :disabled="busy || !ready">提交选题</button>
      </form>
      <p v-if="!ready" class="muted">模块后端部署中，提交按钮暂不可用。</p>
    </section>

    <footer class="campus-footnote">湘潭理工学院 · KnowOrder 教学空间<span>身份与资料权限由服务器校验</span></footer>
  </div>
</template>

<style src="../campus.css"></style>
<style scoped>
.banner { margin-bottom: 20px; }
.thesis-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr)); gap: 14px; }
.thesis-card { border: 1px solid #e2e7ed; border-radius: 9px; padding: 16px 18px; background: #fdfbf9; }
.thesis-head { display: flex; justify-content: space-between; gap: 10px; align-items: center; }
.thesis-head strong { color: #21374e; }
.thesis-card p { margin: 6px 0; font-size: 13px; }
.thesis-form label { flex-basis: 100%; }
.thesis-form textarea { width: 100%; font: inherit; font-size: 13px; border: 1px solid #ded5d1; border-radius: 6px; padding: 12px; resize: vertical; line-height: 1.8; color: #443b38; }
.not-ready { display: flex; gap: 16px; align-items: flex-start; padding: 18px; background: #faf6f2; border: 1px dashed #d8c6b8; border-radius: 9px; }
.not-ready h3 { margin: 0 0 4px; color: #8f2428; font-size: 15px; }
.not-ready p { margin: 0; color: #697b8e; font-size: 13px; }
.empty-mark { font-size: 26px; color: #ac272a; }
</style>
