<script setup lang="ts">
import { useRouter } from 'vue-router'

/** 学生端页面内 tab 导航（不挂全局菜单）；active 对应当前页面 key */
const props = defineProps<{ active: string }>()
const emit = defineEmits<{ (e: 'navigate', key: string): void }>()
const router = useRouter()

const items = [
  { key: 'home', label: '学习首页', path: '/platform/campus/student' },
  { key: 'courses', label: '我的课程', path: '/platform/campus/student/courses' },
  { key: 'timetable', label: '我的课表', path: '/platform/campus/student/timetable' },
  { key: 'grades', label: '成绩与学分', path: '/platform/campus/student/grades' },
  { key: 'thesis', label: '毕业设计', path: '/platform/campus/student/thesis' },
]

function go(key: string, path: string) {
  if (key === props.active) return
  const matched = router.resolve(path)
  if (matched && matched.matched && matched.matched.length > 0) {
    router.push(path).catch(() => {})
  } else {
    // 路由尚未由平台接入时，交由宿主页面自行处理（如 query tab 回退）
    emit('navigate', key)
  }
}
</script>

<template>
  <nav class="portal-nav" aria-label="学生端导航">
    <button
      v-for="item in items"
      :key="item.key"
      :class="{ selected: active === item.key }"
      @click="go(item.key, item.path)"
    >{{ item.label }}</button>
  </nav>
</template>

<style scoped>
.portal-nav {
  display: flex;
  gap: 4px;
  overflow-x: auto;
  margin-bottom: 24px;
  border-bottom: 1px solid #e2e7ed;
  padding-bottom: 0;
}
.portal-nav button {
  border: 0;
  border-bottom: 3px solid transparent;
  background: none;
  color: #657489;
  padding: 10px 16px 11px;
  font-size: 15px;
  border-radius: 0;
  white-space: nowrap;
}
.portal-nav button:hover {
  background: none;
  border-color: transparent;
  color: #32465c;
}
.portal-nav button.selected {
  color: #8f2428;
  border-bottom-color: #ac272a;
  font-weight: 600;
}
</style>
