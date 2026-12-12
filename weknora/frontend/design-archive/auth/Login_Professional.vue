<template>
  <div class="login-professional">
    <!-- 背景装饰 -->
    <div class="bg-decoration">
      <div class="bg-gradient"></div>
      <div class="bg-grid"></div>
      <div class="bg-glow bg-glow-1"></div>
      <div class="bg-glow bg-glow-2"></div>
    </div>

    <!-- 主内容容器 -->
    <div class="login-container">
      <!-- 左侧品牌区 -->
      <div class="brand-section">
        <div class="brand-content">
          <!-- Logo -->
          <div class="brand-logo">
            <img src="/xtit/wordmark.png" alt="湘潭理工学院" class="school-logo" />
          </div>

          <!-- 大标题 -->
          <h1 class="brand-title">KnowOrder</h1>
          <p class="brand-subtitle">知序教学空间</p>
          <p class="brand-tagline">智能化教学管理平台 · 计算机科学与技术专业</p>

          <!-- 特性展示 -->
          <div class="features">
            <div class="feature-item">
              <div class="feature-icon">
                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/>
                  <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/>
                </svg>
              </div>
              <div class="feature-text">
                <h3>在线课程管理</h3>
                <p>全流程课程、考试、作业管理</p>
              </div>
            </div>

            <div class="feature-item">
              <div class="feature-icon">
                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <path d="M12 2L2 7l10 5 10-5-10-5z"/>
                  <path d="M2 17l10 5 10-5M2 12l10 5 10-5"/>
                </svg>
              </div>
              <div class="feature-text">
                <h3>AI 智能助教</h3>
                <p>个性化学习建议和智能答疑</p>
              </div>
            </div>

            <div class="feature-item">
              <div class="feature-icon">
                <svg width="32" height="32" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/>
                </svg>
              </div>
              <div class="feature-text">
                <h3>学习数据分析</h3>
                <p>可视化学习进度和成绩分析</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧登录区 -->
      <div class="login-section">
        <div class="login-card">
          <!-- 登录头部 -->
          <div class="login-header">
            <h2>欢迎回来</h2>
            <p>登录您的 KnowOrder 账户</p>
          </div>

          <!-- 登录表单 -->
          <form @submit.prevent="handleLogin" class="login-form">
            <!-- 学号输入 -->
            <div class="form-group">
              <label for="studentId" class="form-label">学号</label>
              <input
                id="studentId"
                v-model="form.studentId"
                type="text"
                placeholder="请输入您的学号"
                autocomplete="username"
                required
                class="form-input"
              />
            </div>

            <!-- 密码输入 -->
            <div class="form-group">
              <label for="password" class="form-label">密码</label>
              <input
                id="password"
                v-model="form.password"
                type="password"
                placeholder="请输入密码"
                autocomplete="current-password"
                required
                class="form-input"
              />
            </div>

            <!-- 验证码 -->
            <div class="form-group">
              <label for="captcha" class="form-label">验证码</label>
              <div class="captcha-wrapper">
                <input
                  id="captcha"
                  v-model="form.captcha"
                  type="text"
                  placeholder="请输入验证码"
                  maxlength="4"
                  required
                  class="form-input captcha-input"
                />
                <div class="captcha-display">
                  <img
                    :src="captchaUrl"
                    @click="refreshCaptcha"
                    class="captcha-image"
                    alt="验证码"
                  />
                  <button
                    type="button"
                    @click="refreshCaptcha"
                    class="captcha-refresh-btn"
                    title="刷新验证码"
                  >
                    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <path d="M21.5 2v6h-6M2.5 22v-6h6M2 11.5a10 10 0 0 1 18.8-4.3M22 12.5a10 10 0 0 1-18.8 4.2"/>
                    </svg>
                  </button>
                </div>
              </div>
            </div>

            <!-- 记住我 -->
            <div class="form-options">
              <label class="checkbox-label">
                <input type="checkbox" v-model="rememberMe" />
                <span>记住我</span>
              </label>
              <a href="#" class="forgot-link">忘记密码？</a>
            </div>

            <!-- 登录按钮 -->
            <button
              type="submit"
              :disabled="loading"
              class="login-button"
            >
              <span v-if="!loading">登录</span>
              <span v-else class="loading-content">
                <span class="loading-spinner"></span>
                登录中...
              </span>
            </button>
          </form>

          <!-- 登录提示 -->
          <div class="login-footer">
            <div class="tip-box">
              <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <circle cx="12" cy="12" r="10"/>
                <line x1="12" y1="16" x2="12" y2="12"/>
                <line x1="12" y1="8" x2="12.01" y2="8"/>
              </svg>
              <div class="tip-content">
                <p><strong>首次登录提示</strong></p>
                <p>默认密码为 <code>123456</code>，登录后请及时修改密码并绑定邮箱</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 页脚 -->
    <footer class="login-footer-bar">
      <p>© 2026 湘潭理工学院 · 计算机科学与技术学院 · KnowOrder 教学平台</p>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'
import { ElMessage } from 'element-plus'
import { authApi } from '@/api/auth'

const router = useRouter()
const campus = useCampusStore()

// 表单数据
const form = ref({
  studentId: '',
  password: '',
  captcha: ''
})

const rememberMe = ref(false)
const loading = ref(false)
const captchaUrl = ref('')

// 获取验证码
const refreshCaptcha = async () => {
  try {
    const response = await authApi.getCaptcha()
    captchaUrl.value = response.data.captchaUrl
    form.value.captcha = ''
  } catch (error) {
    ElMessage.error('获取验证码失败')
  }
}

// 处理登录
const handleLogin = async () => {
  if (loading.value) return

  loading.value = true

  try {
    const response = await authApi.login({
      studentId: form.value.studentId,
      password: form.value.password,
      captcha: form.value.captcha,
      rememberMe: rememberMe.value
    })

    if (response.code === 200) {
      // 保存用户信息
      campus.setUser(response.data.user)
      campus.setToken(response.data.token)

      ElMessage.success('登录成功')

      // 跳转到首页
      router.push('/campus/home')
    } else {
      ElMessage.error(response.message || '登录失败')
      refreshCaptcha()
    }
  } catch (error: any) {
    ElMessage.error(error.message || '登录失败，请稍后重试')
    refreshCaptcha()
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  refreshCaptcha()
})
</script>

<style scoped>
.login-professional {
  min-height: 100vh;
  position: relative;
  display: flex;
  flex-direction: column;
  background: #fafbfc;
}

/* ========== 背景装饰 ========== */
.bg-decoration {
  position: fixed;
  inset: 0;
  z-index: 0;
  overflow: hidden;
  pointer-events: none;
}

.bg-gradient {
  position: absolute;
  inset: 0;
  background: linear-gradient(135deg, #f0f9ff 0%, #fafbfc 50%, #f5f3ff 100%);
}

.bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(37, 99, 235, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(37, 99, 235, 0.03) 1px, transparent 1px);
  background-size: 64px 64px;
}

.bg-glow {
  position: absolute;
  width: 600px;
  height: 600px;
  border-radius: 50%;
  filter: blur(100px);
  opacity: 0.3;
  animation: float 20s ease-in-out infinite;
}

.bg-glow-1 {
  top: -200px;
  left: -200px;
  background: radial-gradient(circle, #3b82f6 0%, transparent 70%);
}

.bg-glow-2 {
  bottom: -200px;
  right: -200px;
  background: radial-gradient(circle, #8b5cf6 0%, transparent 70%);
  animation-delay: -10s;
}

@keyframes float {
  0%, 100% {
    transform: translate(0, 0) scale(1);
  }
  25% {
    transform: translate(50px, -50px) scale(1.1);
  }
  50% {
    transform: translate(-30px, 50px) scale(0.9);
  }
  75% {
    transform: translate(40px, 30px) scale(1.05);
  }
}

/* ========== 主容器 ========== */
.login-container {
  position: relative;
  z-index: 1;
  flex: 1;
  display: grid;
  grid-template-columns: 1fr 1fr;
  max-width: 1600px;
  width: 100%;
  margin: 0 auto;
  padding: 80px 64px;
  gap: 96px;
}

/* ========== 品牌区 ========== */
.brand-section {
  display: flex;
  align-items: center;
  justify-content: center;
}

.brand-content {
  max-width: 580px;
}

.brand-logo {
  margin-bottom: 48px;
}

.school-logo {
  height: 64px;
  width: auto;
}

.brand-title {
  font-size: 72px;
  font-weight: 700;
  line-height: 1.1;
  color: #0f172a;
  margin: 0 0 16px 0;
  letter-spacing: -0.02em;
}

.brand-subtitle {
  font-size: 32px;
  font-weight: 600;
  color: #2563eb;
  margin: 0 0 12px 0;
}

.brand-tagline {
  font-size: 18px;
  color: #64748b;
  margin: 0 0 64px 0;
  line-height: 1.6;
}

/* 特性列表 */
.features {
  display: flex;
  flex-direction: column;
  gap: 32px;
}

.feature-item {
  display: flex;
  gap: 24px;
  align-items: flex-start;
}

.feature-icon {
  flex-shrink: 0;
  width: 64px;
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #eff6ff 0%, #f5f3ff 100%);
  border-radius: 16px;
  color: #2563eb;
}

.feature-text h3 {
  font-size: 20px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 8px 0;
}

.feature-text p {
  font-size: 16px;
  color: #64748b;
  margin: 0;
  line-height: 1.6;
}

/* ========== 登录区 ========== */
.login-section {
  display: flex;
  align-items: center;
  justify-content: center;
}

.login-card {
  width: 100%;
  max-width: 520px;
  background: #ffffff;
  border-radius: 32px;
  padding: 64px;
  box-shadow:
    0 20px 60px rgba(0, 0, 0, 0.08),
    0 4px 12px rgba(0, 0, 0, 0.04);
  border: 1px solid rgba(226, 232, 240, 0.8);
}

.login-header {
  margin-bottom: 48px;
}

.login-header h2 {
  font-size: 36px;
  font-weight: 700;
  color: #0f172a;
  margin: 0 0 12px 0;
  letter-spacing: -0.01em;
}

.login-header p {
  font-size: 16px;
  color: #64748b;
  margin: 0;
}

/* ========== 表单 ========== */
.login-form {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.form-label {
  font-size: 15px;
  font-weight: 600;
  color: #0f172a;
}

.form-input {
  width: 100%;
  height: 56px;
  padding: 0 20px;
  font-size: 16px;
  color: #0f172a;
  background: #ffffff;
  border: 2px solid #e2e8f0;
  border-radius: 14px;
  transition: all 0.2s;
  outline: none;
}

.form-input::placeholder {
  color: #94a3b8;
}

.form-input:hover {
  border-color: #cbd5e1;
}

.form-input:focus {
  border-color: #3b82f6;
  background: #ffffff;
  box-shadow: 0 0 0 4px #eff6ff;
}

/* 验证码 */
.captcha-wrapper {
  display: flex;
  gap: 16px;
}

.captcha-input {
  flex: 1;
}

.captcha-display {
  flex-shrink: 0;
  display: flex;
  gap: 8px;
  align-items: center;
}

.captcha-image {
  height: 56px;
  width: 120px;
  border-radius: 12px;
  border: 2px solid #e2e8f0;
  cursor: pointer;
  transition: all 0.2s;
}

.captcha-image:hover {
  border-color: #cbd5e1;
  transform: scale(1.02);
}

.captcha-refresh-btn {
  width: 56px;
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f8fafc;
  border: 2px solid #e2e8f0;
  border-radius: 12px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
}

.captcha-refresh-btn:hover {
  background: #f1f5f9;
  border-color: #cbd5e1;
  color: #2563eb;
}

/* 表单选项 */
.form-options {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.checkbox-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  color: #475569;
  cursor: pointer;
}

.checkbox-label input[type="checkbox"] {
  width: 18px;
  height: 18px;
  cursor: pointer;
}

.forgot-link {
  font-size: 15px;
  color: #2563eb;
  text-decoration: none;
  font-weight: 500;
}

.forgot-link:hover {
  color: #1e40af;
  text-decoration: underline;
}

/* 登录按钮 */
.login-button {
  width: 100%;
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-size: 17px;
  font-weight: 600;
  color: #ffffff;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  border: none;
  border-radius: 14px;
  cursor: pointer;
  transition: all 0.25s;
  box-shadow: 0 4px 12px rgba(37, 99, 235, 0.3);
  margin-top: 8px;
}

.login-button:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 8px 20px rgba(37, 99, 235, 0.4);
}

.login-button:active:not(:disabled) {
  transform: translateY(0);
}

.login-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none;
}

.loading-content {
  display: flex;
  align-items: center;
  gap: 12px;
}

.loading-spinner {
  width: 18px;
  height: 18px;
  border: 2px solid rgba(255, 255, 255, 0.3);
  border-top-color: #ffffff;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

/* 登录提示 */
.login-footer {
  margin-top: 32px;
}

.tip-box {
  display: flex;
  gap: 16px;
  padding: 20px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 14px;
}

.tip-box svg {
  flex-shrink: 0;
  color: #3b82f6;
  margin-top: 2px;
}

.tip-content {
  flex: 1;
}

.tip-content p {
  font-size: 14px;
  color: #475569;
  margin: 0 0 6px 0;
  line-height: 1.6;
}

.tip-content p:last-child {
  margin: 0;
}

.tip-content strong {
  color: #0f172a;
  font-weight: 600;
}

.tip-content code {
  padding: 2px 6px;
  background: #e2e8f0;
  border-radius: 4px;
  font-family: 'Monaco', 'Courier New', monospace;
  font-size: 13px;
  color: #2563eb;
}

/* ========== 页脚 ========== */
.login-footer-bar {
  position: relative;
  z-index: 1;
  text-align: center;
  padding: 32px;
  color: #64748b;
  font-size: 14px;
}

.login-footer-bar p {
  margin: 0;
}

/* ========== 响应式 ========== */
@media (max-width: 1280px) {
  .login-container {
    gap: 64px;
    padding: 64px 48px;
  }

  .brand-title {
    font-size: 60px;
  }
}

@media (max-width: 1024px) {
  .login-container {
    grid-template-columns: 1fr;
    gap: 48px;
    padding: 48px 32px;
  }

  .brand-section {
    display: none;
  }

  .login-card {
    padding: 48px;
  }
}

@media (max-width: 640px) {
  .login-card {
    padding: 32px;
    border-radius: 24px;
  }

  .login-header h2 {
    font-size: 28px;
  }

  .form-input,
  .login-button {
    height: 52px;
  }
}
</style>
