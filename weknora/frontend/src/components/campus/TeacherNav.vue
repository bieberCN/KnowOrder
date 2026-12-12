<script setup lang="ts">
import { useRouter } from 'vue-router'

/** 教师端页面内 tab 导航（不挂全局菜单）；active 对应当前页面 key */
const props = defineProps<{ active: string }>()
const emit = defineEmits<{ (e: 'navigate', key: string): void }>()
const router = useRouter()

const items = [
  { key: 'home', label: '教学首页', path: '/platform/campus/teacher' },
  { key: 'materials', label: '备课与资料', path: '/platform/campus/teacher/materials' },
  { key: 'exams', label: '题库与考试', path: '/platform/campus/teacher/exams' },
  { key: 'gradebook', label: '成绩册', path: '/platform/campus/teacher/gradebook' },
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
  <nav class="portal-nav" aria-label="教师端导航">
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
