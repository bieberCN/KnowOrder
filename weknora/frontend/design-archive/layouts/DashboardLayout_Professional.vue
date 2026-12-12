<template>
  <div class="dashboard-professional" :class="`portal-${currentPortal}`">
    <!-- 侧边栏 -->
    <aside class="sidebar-pro" :class="{ collapsed: sidebarCollapsed }">
      <!-- 侧边栏头部 -->
      <div class="sidebar-header">
        <div class="brand-section" v-if="!sidebarCollapsed">
          <img src="/xtit/wordmark.png" alt="XTIT" class="brand-logo">
          <div class="brand-info">
            <h1 class="brand-title">KnowOrder</h1>
            <p class="brand-subtitle">知序教学空间</p>
          </div>
        </div>
        <div class="brand-compact" v-else>
          <div class="brand-icon">K</div>
        </div>
      </div>

      <!-- 导航菜单 -->
      <nav class="sidebar-nav">
        <div class="nav-section">
          <router-link
            v-for="item in mainNavItems"
            :key="item.path"
            :to="item.path"
            class="nav-item"
            :class="{ active: isActive(item.path) }"
          >
            <div class="nav-icon" v-html="item.icon"></div>
            <span class="nav-label" v-if="!sidebarCollapsed">{{ item.label }}</span>
            <span class="nav-badge" v-if="item.badge && !sidebarCollapsed">{{ item.badge }}</span>
          </router-link>
        </div>

        <div class="nav-divider" v-if="!sidebarCollapsed"></div>

        <div class="nav-section">
          <router-link
            v-for="item in secondaryNavItems"
            :key="item.path"
            :to="item.path"
            class="nav-item"
            :class="{ active: isActive(item.path) }"
          >
            <div class="nav-icon" v-html="item.icon"></div>
            <span class="nav-label" v-if="!sidebarCollapsed">{{ item.label }}</span>
          </router-link>
        </div>
      </nav>

      <!-- 侧边栏底部 -->
      <div class="sidebar-footer">
        <!-- 折叠按钮 -->
        <button @click="toggleSidebar" class="collapse-btn" title="折叠侧边栏">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline :points="sidebarCollapsed ? '9 18 15 12 9 6' : '15 18 9 12 15 6'"/>
          </svg>
        </button>

        <!-- 用户信息 -->
        <div class="user-profile" v-if="!sidebarCollapsed">
          <div class="user-avatar">{{ userInitial }}</div>
          <div class="user-info">
            <p class="user-name">{{ campus.user?.name || '用户' }}</p>
            <p class="user-role">{{ portalLabel }}</p>
          </div>
          <button class="user-menu-trigger">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="12" cy="12" r="1"/>
              <circle cx="12" cy="5" r="1"/>
              <circle cx="12" cy="19" r="1"/>
            </svg>
          </button>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <div class="main-content-pro">
      <!-- 顶部栏 -->
      <header class="topbar-pro">
        <div class="topbar-left">
          <h1 class="page-title">{{ pageTitle }}</h1>
          <p class="page-subtitle" v-if="pageSubtitle">{{ pageSubtitle }}</p>
        </div>

        <div class="topbar-right">
          <!-- 搜索框 -->
          <div class="search-box">
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="11" cy="11" r="8"/>
              <path d="m21 21-4.35-4.35"/>
            </svg>
            <input
              type="text"
              placeholder="搜索课程、考试、知识点..."
              class="search-input"
            />
            <kbd class="search-kbd">⌘K</kbd>
          </div>

          <!-- 三端切换 -->
          <div class="portal-switcher">
            <button
              v-for="portal in portals"
              :key="portal.value"
              @click="switchPortal(portal.value)"
              class="portal-btn"
              :class="{ active: currentPortal === portal.value }"
              :title="portal.label"
            >
              <span class="portal-icon" v-html="portal.icon"></span>
              <span class="portal-label">{{ portal.label }}</span>
            </button>
          </div>

          <!-- 通知 -->
          <button class="icon-btn" title="通知">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9"/>
              <path d="M13.73 21a2 2 0 0 1-3.46 0"/>
            </svg>
            <span class="notification-dot"></span>
          </button>

          <!-- 用户菜单 -->
          <div class="user-menu-pro">
            <button class="user-menu-btn">
              <div class="avatar-small">{{ userInitial }}</div>
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                <polyline points="6 9 12 15 18 9"/>
              </svg>
            </button>
          </div>
        </div>
      </header>

      <!-- 页面内容 -->
      <main class="page-content-pro">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'

const route = useRoute()
const router = useRouter()
const campus = useCampusStore()

// 状态
const sidebarCollapsed = ref(false)
const currentPortal = computed(() => campus.portal || 'student')

// 页面标题
const pageTitle = computed(() => {
  const path = route.path
  if (path.includes('/home')) return '首页'
  if (path.includes('/courses')) return '课程管理'
  if (path.includes('/exams')) return '考试中心'
  if (path.includes('/library')) return '知识库'
  if (path.includes('/analytics')) return '数据分析'
  if (path.includes('/settings')) return '设置'
  return 'KnowOrder'
})

const pageSubtitle = computed(() => {
  const path = route.path
  if (path.includes('/home')) return '欢迎回来，开始今天的学习'
  if (path.includes('/courses')) return '管理和查看您的课程'
  return ''
})

// 三端配置
const portals = [
  {
    value: 'student',
    label: '学生端',
    icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M22 10v6M2 10l10-5 10 5-10 5z"/><path d="M6 12v5c3 3 9 3 12 0v-5"/></svg>'
  },
  {
    value: 'teacher',
    label: '教师端',
    icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="2" y="7" width="20" height="14" rx="2"/><path d="M16 21V5a2 2 0 0 0-2-2h-4a2 2 0 0 0-2 2v16"/></svg>'
  },
  {
    value: 'academic',
    label: '教务端',
    icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>'
  }
]

// 主导航
const mainNavItems = computed(() => [
  {
    path: '/campus/home',
    label: '首页',
    icon: '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>'
  },
  {
    path: '/campus/courses',
    label: '课程',
    icon: '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>'
  },
  {
    path: '/campus/exams',
    label: '考试',
    icon: '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/></svg>',
    badge: campus.pendingExams || undefined
  },
  {
    path: '/campus/library',
    label: '知识库',
    icon: '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>'
  },
  {
    path: '/campus/analytics',
    label: '数据分析',
    icon: '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><polyline points="22 12 18 12 15 21 9 3 6 12 2 12"/></svg>'
  }
])

// 次要导航
const secondaryNavItems = [
  {
    path: '/campus/settings',
    label: '设置',
    icon: '<svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="3"/><path d="M12 1v6m0 6v6M5.64 5.64l4.24 4.24m4.24 4.24l4.24 4.24M1 12h6m6 0h6M5.64 18.36l4.24-4.24m4.24-4.24l4.24-4.24"/></svg>'
  }
]

// 用户相关
const userInitial = computed(() => {
  const name = campus.user?.name || '用户'
  return name.charAt(0).toUpperCase()
})

const portalLabel = computed(() => {
  const portal = portals.find(p => p.value === currentPortal.value)
  return portal?.label || '学生端'
})

// 方法
const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

const isActive = (path: string) => {
  return route.path.startsWith(path)
}

const switchPortal = (portal: string) => {
  campus.setPortal(portal)
  router.push('/campus/home')
}
</script>

<style scoped>
.dashboard-professional {
  display: flex;
  min-height: 100vh;
  background: #f8fafc;
}

/* ========== 侧边栏 ========== */
.sidebar-pro {
  width: 280px;
  background: #ffffff;
  border-right: 1px solid #e2e8f0;
  display: flex;
  flex-direction: column;
  transition: width 0.3s;
  flex-shrink: 0;
}

.sidebar-pro.collapsed {
  width: 80px;
}

/* 侧边栏头部 */
.sidebar-header {
  padding: 32px 24px;
  border-bottom: 1px solid #f1f5f9;
}

.brand-section {
  display: flex;
  align-items: center;
  gap: 16px;
}

.brand-logo {
  width: 48px;
  height: 48px;
  object-fit: contain;
}

.brand-info {
  flex: 1;
}

.brand-title {
  font-size: 20px;
  font-weight: 700;
  color: #0f172a;
  margin: 0 0 2px 0;
  line-height: 1.2;
}

.brand-subtitle {
  font-size: 12px;
  color: #64748b;
  margin: 0;
}

.brand-compact {
  display: flex;
  justify-content: center;
}

.brand-icon {
  width: 48px;
  height: 48px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  color: #ffffff;
  font-size: 24px;
  font-weight: 700;
  border-radius: 12px;
}

/* 导航菜单 */
.sidebar-nav {
  flex: 1;
  padding: 24px 16px;
  overflow-y: auto;
}

.nav-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.nav-divider {
  height: 1px;
  background: #f1f5f9;
  margin: 16px 8px;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 14px 16px;
  color: #475569;
  text-decoration: none;
  border-radius: 12px;
  transition: all 0.2s;
  position: relative;
  font-size: 15px;
  font-weight: 500;
}

.nav-item:hover {
  background: #f8fafc;
  color: #0f172a;
}

.nav-item.active {
  background: #eff6ff;
  color: #2563eb;
}

.nav-icon {
  flex-shrink: 0;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.nav-icon :deep(svg) {
  width: 24px;
  height: 24px;
}

.nav-label {
  flex: 1;
}

.nav-badge {
  padding: 2px 8px;
  font-size: 12px;
  font-weight: 600;
  background: #ef4444;
  color: #ffffff;
  border-radius: 999px;
  min-width: 20px;
  text-align: center;
}

.sidebar-pro.collapsed .nav-item {
  justify-content: center;
  padding: 14px;
}

.sidebar-pro.collapsed .nav-label,
.sidebar-pro.collapsed .nav-badge {
  display: none;
}

/* 侧边栏底部 */
.sidebar-footer {
  padding: 16px;
  border-top: 1px solid #f1f5f9;
}

.collapse-btn {
  width: 100%;
  height: 44px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
  margin-bottom: 16px;
}

.collapse-btn:hover {
  background: #f1f5f9;
  color: #2563eb;
  border-color: #cbd5e1;
}

.user-profile {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: #f8fafc;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.2s;
}

.user-profile:hover {
  background: #f1f5f9;
}

.user-avatar {
  width: 44px;
  height: 44px;
  border-radius: 10px;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  font-weight: 600;
  flex-shrink: 0;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  font-size: 14px;
  font-weight: 600;
  color: #0f172a;
  margin: 0 0 2px 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-role {
  font-size: 12px;
  color: #64748b;
  margin: 0;
}

.user-menu-trigger {
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  border: none;
  color: #64748b;
  cursor: pointer;
  border-radius: 8px;
  transition: all 0.2s;
}

.user-menu-trigger:hover {
  background: #e2e8f0;
  color: #0f172a;
}

/* ========== 主内容区 ========== */
.main-content-pro {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

/* 顶部栏 */
.topbar-pro {
  height: 80px;
  background: #ffffff;
  border-bottom: 1px solid #e2e8f0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 40px;
  gap: 32px;
}

.topbar-left {
  flex: 1;
  min-width: 0;
}

.page-title {
  font-size: 24px;
  font-weight: 700;
  color: #0f172a;
  margin: 0 0 4px 0;
  line-height: 1.2;
}

.page-subtitle {
  font-size: 14px;
  color: #64748b;
  margin: 0;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

/* 搜索框 */
.search-box {
  display: flex;
  align-items: center;
  gap: 12px;
  width: 320px;
  height: 44px;
  padding: 0 16px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  transition: all 0.2s;
}

.search-box:focus-within {
  background: #ffffff;
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px #eff6ff;
}

.search-box svg {
  color: #64748b;
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  border: none;
  background: transparent;
  font-size: 14px;
  color: #0f172a;
  outline: none;
}

.search-input::placeholder {
  color: #94a3b8;
}

.search-kbd {
  padding: 4px 8px;
  font-size: 12px;
  font-family: 'Monaco', monospace;
  color: #64748b;
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 6px;
}

/* 三端切换 */
.portal-switcher {
  display: flex;
  gap: 4px;
  padding: 4px;
  background: #f8fafc;
  border-radius: 10px;
}

.portal-btn {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 14px;
  font-size: 14px;
  font-weight: 500;
  color: #64748b;
  background: transparent;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s;
}

.portal-btn:hover {
  color: #0f172a;
  background: rgba(255, 255, 255, 0.5);
}

.portal-btn.active {
  color: #2563eb;
  background: #ffffff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.portal-icon :deep(svg) {
  width: 18px;
  height: 18px;
}

/* 图标按钮 */
.icon-btn {
  position: relative;
  width: 44px;
  height: 44px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  color: #64748b;
  cursor: pointer;
  transition: all 0.2s;
}

.icon-btn:hover {
  background: #f1f5f9;
  color: #0f172a;
  border-color: #cbd5e1;
}

.notification-dot {
  position: absolute;
  top: 10px;
  right: 10px;
  width: 8px;
  height: 8px;
  background: #ef4444;
  border: 2px solid #ffffff;
  border-radius: 50%;
}

/* 用户菜单 */
.user-menu-pro {
  position: relative;
}

.user-menu-btn {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 12px 6px 6px;
  background: #f8fafc;
  border: 1px solid #e2e8f0;
  border-radius: 10px;
  cursor: pointer;
  transition: all 0.2s;
}

.user-menu-btn:hover {
  background: #f1f5f9;
  border-color: #cbd5e1;
}

.avatar-small {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: linear-gradient(135deg, #3b82f6 0%, #2563eb 100%);
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  font-weight: 600;
}

.user-menu-btn svg {
  color: #64748b;
}

/* 页面内容 */
.page-content-pro {
  flex: 1;
  padding: 40px;
  overflow-y: auto;
}

/* ========== 响应式 ========== */
@media (max-width: 1024px) {
  .search-box {
    width: 240px;
  }

  .portal-label {
    display: none;
  }

  .page-content-pro {
    padding: 24px;
  }
}

@media (max-width: 768px) {
  .sidebar-pro {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    z-index: 100;
    transform: translateX(-100%);
  }

  .sidebar-pro:not(.collapsed) {
    transform: translateX(0);
  }

  .search-box {
    display: none;
  }

  .topbar-pro {
    padding: 0 24px;
  }

  .page-content-pro {
    padding: 20px;
  }
}
</style>
