<template>
  <div class="knoworder-dashboard" :class="`portal-${currentPortal}`">
    <!-- 侧边栏 -->
    <aside class="dashboard-sidebar" :class="{ collapsed: sidebarCollapsed }">
      <div class="sidebar-header">
        <div class="logo-section" v-if="!sidebarCollapsed">
          <img src="/xtit/wordmark.png" alt="XTIT" class="sidebar-logo">
          <div class="brand">
            <h1>KnowOrder</h1>
            <p>知序</p>
          </div>
        </div>
        <button @click="toggleSidebar" class="collapse-btn">
          <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
            <polyline :points="sidebarCollapsed ? '9 18 15 12 9 6' : '15 18 9 12 15 6'"/>
          </svg>
        </button>
      </div>

      <nav class="sidebar-nav">
        <router-link
          v-for="item in navItems"
          :key="item.path"
          :to="item.path"
          class="nav-item"
          :class="{ active: isActive(item.path) }"
        >
          <span class="nav-icon" v-html="item.icon"></span>
          <span class="nav-label" v-if="!sidebarCollapsed">{{ item.label }}</span>
          <span class="nav-badge" v-if="item.badge && !sidebarCollapsed">{{ item.badge }}</span>
        </router-link>
      </nav>

      <div class="sidebar-footer">
        <div class="user-section" v-if="!sidebarCollapsed">
          <div class="user-avatar">{{ userInitial }}</div>
          <div class="user-info">
            <p class="user-name">{{ campus.user?.name || '用户' }}</p>
            <p class="user-role">{{ portalLabel }}</p>
          </div>
        </div>
      </div>
    </aside>

    <!-- 主内容区 -->
    <div class="dashboard-main">
      <!-- 顶部栏 -->
      <header class="dashboard-topbar">
        <div class="topbar-left">
          <h2 class="page-title">{{ pageTitle }}</h2>
        </div>

        <div class="topbar-right">
          <!-- 三端切换 -->
          <div class="portal-switcher">
            <button
              v-for="portal in portals"
              :key="portal.value"
              @click="switchPortal(portal.value)"
              class="portal-btn"
              :class="{ active: currentPortal === portal.value }"
            >
              <span class="portal-icon" v-html="portal.icon"></span>
              <span>{{ portal.label }}</span>
            </button>
          </div>

          <!-- 用户菜单 -->
          <div class="user-menu">
            <t-dropdown :options="userMenuOptions" @click="handleUserMenuClick">
              <button class="user-menu-btn">
                <div class="avatar-small">{{ userInitial }}</div>
                <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                  <polyline points="6 9 12 15 18 9"/>
                </svg>
              </button>
            </t-dropdown>
          </div>
        </div>
      </header>

      <!-- 页面内容 -->
      <main class="dashboard-content">
        <router-view />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useCampusStore } from '@/stores/campus'

const route = useRoute()
const router = useRouter()
const campus = useCampusStore()

// 状态
const sidebarCollapsed = ref(false)
const currentPortal = computed(() => campus.portal || 'student')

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

// 导航项（根据角色动态生成）
const navItems = computed(() => {
  const items = [
    {
      path: '/campus/home',
      label: '首页',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 9l9-7 9 7v11a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/><polyline points="9 22 9 12 15 12 15 22"/></svg>',
      roles: ['student', 'teacher', 'academic']
    },
    {
      path: '/campus/courses',
      label: '课程',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20"/><path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"/></svg>',
      roles: ['student', 'teacher', 'academic']
    },
    {
      path: '/campus/exams',
      label: '考试',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/><polyline points="10 9 9 9 8 9"/></svg>',
      badge: campus.pendingExams || undefined,
      roles: ['student', 'teacher', 'academic']
    },
    {
      path: '/campus/library',
      label: '知识库',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M2 3h6a4 4 0 0 1 4 4v14a3 3 0 0 0-3-3H2z"/><path d="M22 3h-6a4 4 0 0 0-4 4v14a3 3 0 0 1 3-3h7z"/></svg>',
      roles: ['student', 'teacher', 'academic']
    },
    {
      path: '/campus/members',
      label: '成员',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75"/></svg>',
      roles: ['teacher', 'academic']
    },
    {
      path: '/campus/roles',
      label: '权限管理',
      icon: '<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><rect x="3" y="11" width="18" height="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg>',
      roles: ['academic']
    }
  ]

  return items.filter(item => item.roles.includes(currentPortal.value))
})

// 页面标题
const pageTitle = computed(() => {
  const path = route.path
  if (path.includes('/home')) return '首页'
  if (path.includes('/courses')) return '我的课程'
  if (path.includes('/exams')) return '考试'
  if (path.includes('/library')) return '知识库'
  if (path.includes('/members')) return '成员管理'
  if (path.includes('/roles')) return '权限管理'
  return 'KnowOrder'
})

// 用户相关
const userInitial = computed(() => {
  const name = campus.user?.name || '用户'
  return name.charAt(0).toUpperCase()
})

const portalLabel = computed(() => {
  const portal = portals.find(p => p.value === currentPortal.value)
  return portal?.label || '学生端'
})

const userMenuOptions = [
  { content: '个人设置', value: 'settings' },
  { content: '帮助中心', value: 'help' },
  { content: '退出登录', value: 'logout' }
]

// 方法
const toggleSidebar = () => {
  sidebarCollapsed.value = !sidebarCollapsed.value
}

const isActive = (path: string) => {
  return route.path.startsWith(path)
}

const switchPortal = (portal: string) => {
  campus.switchPortal(portal)
  router.push('/campus/home')
}

const handleUserMenuClick = (item: any) => {
  if (item.value === 'logout') {
    campus.logout()
    router.push('/auth/login')
  } else if (item.value === 'settings') {
    router.push('/campus/settings')
  }
}
</script>

<style scoped>
/* ==================== 基础布局 ==================== */
.knoworder-dashboard {
  display: flex;
  height: 100vh;
  overflow: hidden;
  background: #f5f7fa;
}

/* ==================== 侧边栏 ==================== */
.dashboard-sidebar {
  width: 260px;
  background: white;
  border-right: 1px solid #e8eaed;
  display: flex;
  flex-direction: column;
  transition: width 0.3s ease;
  position: relative;
  z-index: 100;
}

.dashboard-sidebar.collapsed {
  width: 72px;
}

.sidebar-header {
  height: 64px;
  padding: 0 1rem;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid #e8eaed;
}

.logo-section {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  flex: 1;
}

.sidebar-logo {
  height: 36px;
  width: auto;
}

.brand h1 {
  font-size: 18px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0;
}

.brand p {
  font-size: 12px;
  color: #666;
  margin: 0;
}

.collapse-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  border: none;
  background: transparent;
  color: #666;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
}

.collapse-btn:hover {
  background: #f5f7fa;
  color: #1a1a1a;
}

/* ==================== 导航 ==================== */
.sidebar-nav {
  flex: 1;
  padding: 1rem 0.75rem;
  overflow-y: auto;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem;
  border-radius: 10px;
  color: #666;
  text-decoration: none;
  transition: all 0.2s;
  margin-bottom: 0.25rem;
  position: relative;
}

.nav-item:hover {
  background: #f5f7fa;
  color: #1a1a1a;
}

.nav-item.active {
  background: linear-gradient(135deg, #667eea15, #764ba215);
  color: #667eea;
  font-weight: 500;
}

.nav-icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
}

.nav-label {
  flex: 1;
  font-size: 14px;
}

.nav-badge {
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  background: #f5222d;
  color: white;
  font-size: 12px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* ==================== 侧边栏底部 ==================== */
.sidebar-footer {
  padding: 1rem;
  border-top: 1px solid #e8eaed;
}

.user-section {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.user-avatar {
  width: 40px;
  height: 40px;
  border-radius: 50%;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 16px;
}

.user-info {
  flex: 1;
  min-width: 0;
}

.user-name {
  font-size: 14px;
  font-weight: 500;
  color: #1a1a1a;
  margin: 0;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.user-role {
  font-size: 12px;
  color: #666;
  margin: 0;
}

/* ==================== 主内容区 ==================== */
.dashboard-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* ==================== 顶部栏 ==================== */
.dashboard-topbar {
  height: 64px;
  background: white;
  border-bottom: 1px solid #e8eaed;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 2rem;
  gap: 2rem;
}

.topbar-left {
  flex: 1;
}

.page-title {
  font-size: 20px;
  font-weight: 600;
  color: #1a1a1a;
  margin: 0;
}

.topbar-right {
  display: flex;
  align-items: center;
  gap: 1.5rem;
}

/* ==================== 三端切换器 ==================== */
.portal-switcher {
  display: flex;
  gap: 0.5rem;
  padding: 4px;
  background: #f5f7fa;
  border-radius: 10px;
}

.portal-btn {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem 1rem;
  border-radius: 8px;
  border: none;
  background: transparent;
  color: #666;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s;
}

.portal-btn:hover {
  color: #1a1a1a;
}

.portal-btn.active {
  background: white;
  color: var(--portal-color, #667eea);
  font-weight: 500;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.portal-icon {
  display: flex;
  align-items: center;
}

/* ==================== 用户菜单 ==================== */
.user-menu-btn {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding: 0.5rem;
  border-radius: 8px;
  border: none;
  background: transparent;
  cursor: pointer;
  transition: all 0.2s;
}

.user-menu-btn:hover {
  background: #f5f7fa;
}

.avatar-small {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: linear-gradient(135deg, #667eea, #764ba2);
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 14px;
}

/* ==================== 页面内容 ==================== */
.dashboard-content {
  flex: 1;
  overflow-y: auto;
  padding: 2rem;
}

/* ==================== 三端主题色 ==================== */
.portal-student {
  --portal-color: #1890ff;
}

.portal-teacher {
  --portal-color: #52c41a;
}

.portal-academic {
  --portal-color: #722ed1;
}

/* ==================== 响应式 ==================== */
@media (max-width: 768px) {
  .dashboard-sidebar {
    position: absolute;
    left: 0;
    top: 0;
    bottom: 0;
    transform: translateX(-100%);
  }

  .dashboard-sidebar.show {
    transform: translateX(0);
  }

  .dashboard-topbar {
    padding: 0 1rem;
  }

  .portal-switcher {
    display: none;
  }

  .dashboard-content {
    padding: 1rem;
  }
}
</style>
