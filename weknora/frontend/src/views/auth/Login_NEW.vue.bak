<template>
  <div class="knoworder-login">
    <!-- 背景渐变 -->
    <div class="login-background">
      <div class="gradient-overlay"></div>
      <div class="pattern-overlay"></div>
    </div>

    <!-- 顶部Logo区域 -->
    <header class="login-header">
      <div class="logo-container">
        <img src="/xtit/wordmark.png" alt="湘潭理工学院" class="school-logo">
        <div class="brand-text">
          <h1>KnowOrder</h1>
          <p>知序教学空间</p>
        </div>
      </div>
    </header>

    <!-- 主登录卡片 -->
    <div class="login-container">
      <div class="login-card">
        <!-- 欢迎信息 -->
        <div class="welcome-section">
          <h2>欢迎使用 KnowOrder</h2>
          <p class="subtitle">{{ campusZh ? '计算机科学与技术专业教学平台' : 'Computer Science Teaching Platform' }}</p>
        </div>

        <!-- 登录表单 -->
        <div class="form-section" v-if="!isRegisterMode">
          <!-- 邀请提示 -->
          <div v-if="inviteLookup" class="invite-notice">
            <div class="invite-icon">🔗</div>
            <div class="invite-text">
              <strong>{{ inviteLookup.tenant_name || '课程' }}邀请您加入</strong>
              <span>登录后即可加入课程</span>
            </div>
          </div>

          <t-form ref="formRef" :data="formData" :rules="formRules" @submit="handleLogin">
            <t-form-item name="email">
              <t-input
                v-model="formData.email"
                :placeholder="$t('auth.email')"
                type="email"
                size="large"
                :disabled="loading"
                class="modern-input"
              >
                <template #prefix-icon>
                  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <path d="M4 4h16c1.1 0 2 .9 2 2v12c0 1.1-.9 2-2 2H4c-1.1 0-2-.9-2-2V6c0-1.1.9-2 2-2z"/>
                    <polyline points="22,6 12,13 2,6"/>
                  </svg>
                </template>
              </t-input>
            </t-form-item>

            <t-form-item name="password">
              <t-input
                v-model="formData.password"
                :placeholder="$t('auth.password')"
                type="password"
                size="large"
                :disabled="loading"
                class="modern-input"
                @enter="handleLogin"
              >
                <template #prefix-icon>
                  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2"/>
                    <path d="M7 11V7a5 5 0 0 1 10 0v4"/>
                  </svg>
                </template>
              </t-input>
            </t-form-item>

            <t-button
              type="submit"
              theme="primary"
              size="large"
              block
              :loading="loading"
              class="login-button"
            >
              <span v-if="!loading">{{ $t('auth.login') }}</span>
              <span v-else>登录中...</span>
            </t-button>
          </t-form>

          <!-- 注册入口 -->
          <div class="register-section" v-if="registrationEnabled">
            <div class="divider">
              <span>{{ campusZh ? '第一次使用？' : 'New to KnowOrder?' }}</span>
            </div>
            <button
              class="register-button"
              :disabled="loading"
              @click="toggleMode"
            >
              {{ $t('auth.createAccount') }}
            </button>
          </div>
        </div>

        <!-- 注册表单（保持原有逻辑） -->
        <div class="form-section" v-else>
          <div class="welcome-section">
            <h2>{{ $t('auth.createAccount') }}</h2>
            <p class="subtitle">{{ campusZh ? '创建您的 KnowOrder 账号' : 'Create your KnowOrder account' }}</p>
          </div>

          <t-form ref="registerFormRef" :data="registerFormData" :rules="registerRules" @submit="handleRegister">
            <t-form-item name="name">
              <t-input
                v-model="registerFormData.name"
                :placeholder="$t('auth.name')"
                size="large"
                :disabled="loading"
                class="modern-input"
              />
            </t-form-item>

            <t-form-item name="email">
              <t-input
                v-model="registerFormData.email"
                :placeholder="$t('auth.email')"
                type="email"
                size="large"
                :disabled="loading"
                class="modern-input"
              />
            </t-form-item>

            <t-form-item name="password">
              <t-input
                v-model="registerFormData.password"
                :placeholder="$t('auth.password')"
                type="password"
                size="large"
                :disabled="loading"
                class="modern-input"
              />
            </t-form-item>

            <t-button
              type="submit"
              theme="primary"
              size="large"
              block
              :loading="loading"
              class="login-button"
            >
              {{ loading ? $t('auth.registering') : $t('auth.register') }}
            </t-button>
          </t-form>

          <div class="back-to-login">
            <button class="text-link" @click="toggleMode" :disabled="loading">
              {{ $t('auth.backToLogin') }}
            </button>
          </div>
        </div>
      </div>

      <!-- 底部信息 -->
      <div class="login-footer">
        <div class="footer-links">
          <a href="/knoworder/about.html" target="_blank" class="footer-link">
            {{ campusZh ? '关于我们' : 'About' }}
          </a>
          <span class="separator">•</span>
          <a href="/knoworder/privacy.html" target="_blank" class="footer-link">
            {{ campusZh ? '隐私政策' : 'Privacy' }}
          </a>
          <span class="separator">•</span>
          <button @click="toggleLanguage" class="footer-link lang-toggle">
            {{ campusZh ? 'English' : '中文' }}
          </button>
        </div>
        <p class="copyright">
          © 2026 湘潭理工学院 计算机科学与技术专业
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { useCampusStore } from '@/stores/campus'
import { authAPI } from '@/api/auth'

const route = useRoute()
const router = useRouter()
const campus = useCampusStore()

// 表单数据
const formData = ref({ email: '', password: '' })
const registerFormData = ref({ name: '', email: '', password: '' })
const formRef = ref()
const registerFormRef = ref()

// 状态
const loading = ref(false)
const isRegisterMode = ref(false)
const inviteLookup = ref<any>(null)
const inviteLookupError = ref('')

// 语言
const campusZh = ref(true)
const registrationEnabled = ref(true)

// 表单验证规则
const formRules = {
  email: [{ required: true, message: '请输入邮箱', type: 'error' }],
  password: [{ required: true, message: '请输入密码', type: 'error' }]
}

const registerRules = {
  name: [{ required: true, message: '请输入姓名', type: 'error' }],
  email: [{ required: true, message: '请输入邮箱', type: 'error' }],
  password: [{ required: true, message: '请输入密码', type: 'error' }]
}

// 切换模式
const toggleMode = () => {
  isRegisterMode.value = !isRegisterMode.value
}

// 切换语言
const toggleLanguage = () => {
  campusZh.value = !campusZh.value
}

// 登录处理
const handleLogin = async () => {
  try {
    loading.value = true
    // 调用登录 API
    const result = await authAPI.login(formData.value)

    MessagePlugin.success('登录成功')

    // 跳转到主页
    router.push('/platform/campus')
  } catch (error: any) {
    MessagePlugin.error(error.message || '登录失败，请检查邮箱和密码')
  } finally {
    loading.value = false
  }
}

// 注册处理
const handleRegister = async () => {
  try {
    loading.value = true
    // 调用注册 API
    const result = await authAPI.register(registerFormData.value)

    MessagePlugin.success('注册成功，请登录')
    isRegisterMode.value = false
  } catch (error: any) {
    MessagePlugin.error(error.message || '注册失败')
  } finally {
    loading.value = false
  }
}

// 初始化
onMounted(() => {
  // 检查邀请链接
  if (route.query.invite) {
    // 加载邀请信息
    inviteLookup.value = { tenant_name: '示例课程' }
  }
})
</script>

<style scoped>
/* ==================== 基础布局 ==================== */
.knoworder-login {
  position: relative;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

/* ==================== 背景 ==================== */
.login-background {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 0;
}

.gradient-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(
    135deg,
    #667eea 0%,
    #764ba2 50%,
    #f093fb 100%
  );
  opacity: 0.9;
}

.pattern-overlay {
  position: absolute;
  inset: 0;
  background-image:
    radial-gradient(circle at 20% 50%, rgba(255, 255, 255, 0.1) 0%, transparent 50%),
    radial-gradient(circle at 80% 80%, rgba(255, 255, 255, 0.1) 0%, transparent 50%);
}

/* ==================== 顶部Logo ==================== */
.login-header {
  position: absolute;
  top: 2rem;
  left: 2rem;
  z-index: 10;
}

.logo-container {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.school-logo {
  height: 48px;
  width: auto;
  filter: drop-shadow(0 2px 8px rgba(0, 0, 0, 0.1));
}

.brand-text h1 {
  font-size: 24px;
  font-weight: 700;
  color: white;
  margin: 0;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.brand-text p {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.9);
  margin: 0;
}

/* ==================== 登录容器 ==================== */
.login-container {
  position: relative;
  z-index: 1;
  width: 100%;
  max-width: 440px;
  padding: 2rem;
}

/* ==================== 登录卡片 ==================== */
.login-card {
  background: white;
  border-radius: 16px;
  padding: 3rem 2.5rem;
  box-shadow:
    0 20px 60px rgba(0, 0, 0, 0.3),
    0 0 0 1px rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(10px);
}

/* ==================== 欢迎区域 ==================== */
.welcome-section {
  text-align: center;
  margin-bottom: 2rem;
}

.welcome-section h2 {
  font-size: 28px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0 0 0.5rem 0;
}

.subtitle {
  font-size: 15px;
  color: #666;
  margin: 0;
}

/* ==================== 邀请提示 ==================== */
.invite-notice {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1rem;
  background: linear-gradient(135deg, #667eea15, #764ba215);
  border-radius: 12px;
  border: 1px solid #667eea30;
  margin-bottom: 1.5rem;
}

.invite-icon {
  font-size: 24px;
}

.invite-text {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.invite-text strong {
  font-size: 14px;
  color: #667eea;
}

.invite-text span {
  font-size: 13px;
  color: #666;
}

/* ==================== 表单样式 ==================== */
.form-section {
  margin-top: 1.5rem;
}

:deep(.modern-input) {
  border-radius: 10px;
  border: 1.5px solid #e0e0e0;
  transition: all 0.3s ease;
}

:deep(.modern-input:hover) {
  border-color: #667eea;
}

:deep(.modern-input:focus-within) {
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

:deep(.t-form-item) {
  margin-bottom: 1.25rem;
}

/* ==================== 按钮样式 ==================== */
.login-button {
  margin-top: 1.5rem;
  height: 48px;
  border-radius: 10px;
  font-size: 16px;
  font-weight: 600;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  transition: all 0.3s ease;
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.3);
}

.login-button:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.login-button:active {
  transform: translateY(0);
}

/* ==================== 注册区域 ==================== */
.register-section {
  margin-top: 2rem;
}

.divider {
  display: flex;
  align-items: center;
  margin: 1.5rem 0;
  color: #999;
  font-size: 14px;
}

.divider::before,
.divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: #e0e0e0;
}

.divider span {
  padding: 0 1rem;
}

.register-button {
  width: 100%;
  height: 44px;
  border-radius: 10px;
  border: 1.5px solid #e0e0e0;
  background: white;
  color: #667eea;
  font-size: 15px;
  font-weight: 500;
  cursor: pointer;
  transition: all 0.3s ease;
}

.register-button:hover {
  border-color: #667eea;
  background: #f8f9ff;
}

/* ==================== 返回登录 ==================== */
.back-to-login {
  text-align: center;
  margin-top: 1.5rem;
}

.text-link {
  color: #667eea;
  font-size: 14px;
  background: none;
  border: none;
  cursor: pointer;
  text-decoration: underline;
}

.text-link:hover {
  color: #764ba2;
}

/* ==================== 底部信息 ==================== */
.login-footer {
  margin-top: 2rem;
  text-align: center;
  color: white;
}

.footer-links {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
  margin-bottom: 1rem;
  font-size: 14px;
}

.footer-link {
  color: rgba(255, 255, 255, 0.9);
  text-decoration: none;
  transition: color 0.2s;
  background: none;
  border: none;
  cursor: pointer;
  font-size: 14px;
}

.footer-link:hover {
  color: white;
  text-decoration: underline;
}

.separator {
  color: rgba(255, 255, 255, 0.5);
}

.copyright {
  font-size: 13px;
  color: rgba(255, 255, 255, 0.7);
  margin: 0;
}

/* ==================== 响应式 ==================== */
@media (max-width: 768px) {
  .login-header {
    top: 1rem;
    left: 1rem;
  }

  .logo-container {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.5rem;
  }

  .school-logo {
    height: 36px;
  }

  .brand-text h1 {
    font-size: 20px;
  }

  .login-card {
    padding: 2rem 1.5rem;
  }

  .welcome-section h2 {
    font-size: 24px;
  }
}
</style>
