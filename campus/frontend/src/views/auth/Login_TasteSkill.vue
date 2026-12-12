<template>
  <div class="auth-page" data-ground="soft">
    <!-- 优雅的背景层 -->
    <div class="page-ground">
      <div class="ground-mist"></div>
      <div class="ground-grid"></div>
    </div>

    <!-- 顶部品牌栏 -->
    <header class="auth-header">
      <div class="brand-mark">
        <img src="/xtit/wordmark.png" alt="湘潭理工学院" class="school-mark" />
        <div class="brand-divider"></div>
        <span class="brand-name">KnowOrder</span>
      </div>
    </header>

    <!-- 主登录卡片 - taste-skill 风格 -->
    <main class="auth-main">
      <div class="auth-card">
        <!-- 卡片内容 -->
        <div class="card-content">
          <div class="auth-heading">
            <h1>登录到 KnowOrder</h1>
            <p class="auth-subtitle">知序教学空间 · 计算机科学与技术专业</p>
          </div>

          <!-- 登录表单 -->
          <form @submit.prevent="handleLogin" class="auth-form">
            <!-- 学号 -->
            <div class="form-field">
              <label for="studentId" class="field-label">学号</label>
              <input
                id="studentId"
                v-model="form.studentId"
                type="text"
                placeholder="请输入您的学号"
                autocomplete="username"
                required
                class="field-input"
              />
            </div>

            <!-- 密码 -->
            <div class="form-field">
              <label for="password" class="field-label">密码</label>
              <input
                id="password"
                v-model="form.password"
                type="password"
                placeholder="请输入密码"
                autocomplete="current-password"
                required
                class="field-input"
              />
            </div>

            <!-- 图片验证码 -->
            <div class="form-field">
              <label for="captcha" class="field-label">验证码</label>
              <div class="captcha-group">
                <input
                  id="captcha"
                  v-model="form.captcha"
                  type="text"
                  placeholder="请输入验证码"
                  maxlength="4"
                  required
                  class="field-input captcha-input"
                />
                <div class="captcha-visual">
                  <img
                    :src="captchaUrl"
                    @click="refreshCaptcha"
                    class="captcha-image"
                    alt="验证码"
                  />
                  <button
                    type="button"
                    @click="refreshCaptcha"
                    class="captcha-refresh"
                    title="刷新验证码"
                  >
                    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M21.5 2v6h-6M2.5 22v-6h6M2 11.5a10 10 0 0 1 18.8-4.3M22 12.5a10 10 0 0 1-18.8 4.2"/>
                    </svg>
                  </button>
                </div>
              </div>
            </div>

            <!-- 提交按钮 -->
            <button
              type="submit"
              :disabled="loading"
              class="btn-submit"
              data-press
            >
              <span v-if="!loading">登录</span>
              <span v-else class="btn-loading">
                <span class="loading-spinner"></span>
                登录中...
              </span>
            </button>
          </form>

          <!-- 底部提示 -->
          <div class="auth-footer">
            <p class="auth-hint">首次登录？默认密码为 <code>123456</code></p>
            <p class="auth-hint">登录后需要修改密码并绑定邮箱</p>
          </div>
        </div>
      </div>

      <!-- 侧边说明（可选） -->
      <div class="auth-aside">
        <div class="feature-list">
          <div class="feature-item">
            <div class="feature-icon">📚</div>
            <div class="feature-text">
              <h3>课程管理</h3>
              <p>在线课程、考试、作业一站式管理</p>
            </div>
          </div>
          <div class="feature-item">
            <div class="feature-icon">🤖</div>
            <div class="feature-text">
              <h3>AI 助教</h3>
              <p>智能答疑、错题分析、学习建议</p>
            </div>
          </div>
          <div class="feature-item">
            <div class="feature-icon">📊</div>
            <div class="feature-text">
              <h3>学习分析</h3>
              <p>可视化学习进度和知识点掌握情况</p>
            </div>
          </div>
        </div>
      </div>
    </main>

    <!-- 底部版权 -->
    <footer class="auth-page-footer">
      <p>© 2026 湘潭理工学院 · 计算机科学与技术学院</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { useCampusStore } from '@/stores/campus'

const router = useRouter()
const campus = useCampusStore()

// 表单数据
const form = ref({
  studentId: '',
  password: '',
  captcha: ''
})

const loading = ref(false)
const captchaUrl = ref('')
const captchaId = ref('')

// 刷新验证码
const refreshCaptcha = async () => {
  try {
    const response = await fetch('/api/v1/auth/captcha')
    captchaId.value = response.headers.get('X-Captcha-Id') || ''

    const blob = await response.blob()
    if (captchaUrl.value) {
      URL.revokeObjectURL(captchaUrl.value)
    }
    captchaUrl.value = URL.createObjectURL(blob)
  } catch (error) {
    MessagePlugin.error('验证码加载失败')
  }
}

// 登录处理
const handleLogin = async () => {
  if (!form.value.studentId || !form.value.password || !form.value.captcha) {
    MessagePlugin.warning('请填写完整信息')
    return
  }

  loading.value = true

  try {
    // TODO: 实现真实的登录 API 调用
    // const response = await authAPI.login({
    //   studentId: form.value.studentId,
    //   password: form.value.password,
    //   captcha: form.value.captcha,
    //   captchaId: captchaId.value
    // })

    console.log('登录数据:', {
      studentId: form.value.studentId,
      captchaId: captchaId.value
    })

    MessagePlugin.success('登录成功')

    // 模拟登录成功
    setTimeout(() => {
      router.push('/campus/home')
    }, 500)
  } catch (error: any) {
    MessagePlugin.error(error.message || '登录失败')
    // 刷新验证码
    refreshCaptcha()
  } finally {
    loading.value = false
  }
}

// 初始化
onMounted(() => {
  refreshCaptcha()
})
</script>

<style scoped>
/* ==================== taste-skill 核心原则 ==================== */
/* 1. 卡片几乎不可见 - one step off the page */
/* 2. 细边框、慷慨内边距 */
/* 3. 优雅的背景 - 不是粗暴的渐变 */
/* 4. 专业的细节 - 内边缘高光、微妙阴影 */

/* ==================== 页面容器 ==================== */
.auth-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  position: relative;
  background: #fafaf9;
  --c-page: #fafaf9;
  --c-card: #ffffff;
  --c-border: rgba(0, 0, 0, 0.08);
  --c-text: rgba(0, 0, 0, 0.88);
  --c-text-muted: rgba(0, 0, 0, 0.5);
  --c-brand: #667eea;
}

/* ==================== 背景层 - taste-skill 风格 ==================== */
.page-ground {
  position: fixed;
  inset: 0;
  pointer-events: none;
  z-index: 0;
}

/* 细腻的网格 */
.ground-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(0, 0, 0, 0.02) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 0, 0, 0.02) 1px, transparent 1px);
  background-size: 32px 32px;
}

/* 光晕效果 */
.ground-mist {
  position: absolute;
  inset: 0;
  background: radial-gradient(
    ellipse 800px 600px at 50% 20%,
    rgba(102, 126, 234, 0.08),
    transparent 60%
  );
}

/* ==================== 顶部品牌栏 ==================== */
.auth-header {
  position: relative;
  z-index: 10;
  padding: 24px 32px;
}

.brand-mark {
  display: flex;
  align-items: center;
  gap: 12px;
}

.school-mark {
  height: 32px;
  object-fit: contain;
}

.brand-divider {
  width: 1px;
  height: 20px;
  background: rgba(0, 0, 0, 0.12);
}

.brand-name {
  font-size: 18px;
  font-weight: 600;
  color: var(--c-text);
  letter-spacing: -0.02em;
}

/* ==================== 主内容区 ==================== */
.auth-main {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 64px;
  padding: 48px 32px;
  position: relative;
  z-index: 1;
}

/* ==================== 登录卡片 - taste-skill 风格 ==================== */
.auth-card {
  width: 100%;
  max-width: 420px;
  background: var(--c-card);
  /* 1px 细边框，8% 透明度 */
  border: 1px solid var(--c-border);
  /* 内边缘高光（taste-skill 的标志） */
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.6),
    0 2px 8px rgba(0, 0, 0, 0.04);
  border-radius: 20px;
  /* 慷慨的内边距 - 32px+ */
  padding: 48px 40px;
  transition: box-shadow 0.2s ease;
}

.auth-card:hover {
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.6),
    0 4px 16px rgba(0, 0, 0, 0.08);
}

.card-content {
  display: flex;
  flex-direction: column;
  gap: 32px;
}

/* ==================== 标题区 ==================== */
.auth-heading h1 {
  font-size: 28px;
  font-weight: 600;
  line-height: 1.2;
  color: var(--c-text);
  letter-spacing: -0.03em;
  margin: 0 0 8px 0;
}

.auth-subtitle {
  font-size: 15px;
  line-height: 1.5;
  color: var(--c-text-muted);
  margin: 0;
}

/* ==================== 表单 ==================== */
.auth-form {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.form-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.field-label {
  font-size: 14px;
  font-weight: 500;
  color: var(--c-text);
  letter-spacing: -0.01em;
}

.field-input {
  width: 100%;
  height: 44px;
  padding: 0 16px;
  font-size: 15px;
  color: var(--c-text);
  background: var(--c-card);
  border: 1px solid rgba(0, 0, 0, 0.12);
  border-radius: 10px;
  transition: all 0.15s ease;
  outline: none;
}

.field-input::placeholder {
  color: rgba(0, 0, 0, 0.3);
}

.field-input:hover {
  border-color: rgba(0, 0, 0, 0.2);
}

.field-input:focus {
  border-color: var(--c-brand);
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

/* ==================== 验证码组 ==================== */
.captcha-group {
  display: flex;
  gap: 12px;
}

.captcha-input {
  flex: 1;
}

.captcha-visual {
  display: flex;
  gap: 8px;
  align-items: center;
}

.captcha-image {
  height: 44px;
  width: 120px;
  border-radius: 8px;
  border: 1px solid rgba(0, 0, 0, 0.12);
  cursor: pointer;
  transition: all 0.15s ease;
  object-fit: cover;
}

.captcha-image:hover {
  border-color: rgba(0, 0, 0, 0.2);
  transform: translateY(-1px);
}

.captcha-refresh {
  width: 44px;
  height: 44px;
  border: 1px solid rgba(0, 0, 0, 0.12);
  border-radius: 8px;
  background: var(--c-card);
  color: var(--c-text-muted);
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.15s ease;
}

.captcha-refresh:hover {
  background: rgba(0, 0, 0, 0.02);
  border-color: rgba(0, 0, 0, 0.2);
  color: var(--c-text);
}

.captcha-refresh:active {
  transform: scale(0.95);
}

/* ==================== 提交按钮 - taste-skill 按钮规范 ==================== */
.btn-submit {
  width: 100%;
  height: 48px;
  margin-top: 8px;
  padding: 0 24px;
  font-size: 15px;
  font-weight: 500;
  color: white;
  background: linear-gradient(180deg, var(--c-brand) 0%, #5568d3 100%);
  border: none;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.15s ease;
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.2),
    0 2px 8px rgba(102, 126, 234, 0.3);
}

.btn-submit:hover {
  transform: translateY(-2px);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.2),
    0 6px 16px rgba(102, 126, 234, 0.4);
}

.btn-submit:active {
  transform: translateY(0);
}

.btn-submit:disabled {
  opacity: 0.5;
  cursor: not-allowed;
  transform: none;
}

.btn-loading {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.loading-spinner {
  width: 14px;
  height: 14px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: white;
  border-radius: 50%;
  animation: spin 0.6s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* ==================== 底部提示 ==================== */
.auth-footer {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding-top: 24px;
  border-top: 1px solid rgba(0, 0, 0, 0.06);
}

.auth-hint {
  font-size: 13px;
  line-height: 1.5;
  color: var(--c-text-muted);
  margin: 0;
}

.auth-hint code {
  padding: 2px 6px;
  background: rgba(0, 0, 0, 0.05);
  border-radius: 4px;
  font-family: 'SF Mono', 'Monaco', 'Consolas', monospace;
  font-size: 12px;
  color: var(--c-brand);
}

/* ==================== 侧边说明 ==================== */
.auth-aside {
  width: 360px;
  flex-shrink: 0;
}

.feature-list {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.feature-item {
  display: flex;
  gap: 16px;
  align-items: flex-start;
}

.feature-icon {
  flex-shrink: 0;
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  background: white;
  border: 1px solid rgba(0, 0, 0, 0.08);
  border-radius: 12px;
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.6),
    0 2px 8px rgba(0, 0, 0, 0.04);
}

.feature-text h3 {
  font-size: 16px;
  font-weight: 600;
  color: var(--c-text);
  margin: 0 0 4px 0;
  letter-spacing: -0.01em;
}

.feature-text p {
  font-size: 14px;
  line-height: 1.5;
  color: var(--c-text-muted);
  margin: 0;
}

/* ==================== 页脚 ==================== */
.auth-page-footer {
  position: relative;
  z-index: 10;
  text-align: center;
  padding: 24px 32px;
}

.auth-page-footer p {
  font-size: 13px;
  color: var(--c-text-muted);
  margin: 0;
}

/* ==================== 响应式 ==================== */
@media (max-width: 1024px) {
  .auth-aside {
    display: none;
  }
}

@media (max-width: 640px) {
  .auth-header {
    padding: 16px 20px;
  }

  .brand-name {
    font-size: 16px;
  }

  .auth-main {
    padding: 24px 20px;
  }

  .auth-card {
    padding: 32px 24px;
    border-radius: 16px;
  }

  .auth-heading h1 {
    font-size: 24px;
  }

  .captcha-group {
    flex-direction: column;
  }

  .captcha-visual {
    justify-content: space-between;
  }

  .captcha-image {
    flex: 1;
  }
}
</style>
