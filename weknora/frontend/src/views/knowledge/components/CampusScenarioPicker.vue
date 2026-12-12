<template>
  <section class="campus-presets" :aria-label="zh ? '高校知识库模板' : 'University library templates'">
    <h4>{{ zh ? '从高校场景开始' : 'Start with a university scenario' }}</h4>
    <p>{{ zh ? '模板仅填写名称与用途，可继续修改；不会自动建立分类、配置问答规则或改变共享权限。' : 'Templates fill in editable names and descriptions. They do not create categories, configure answer policies or change access.' }}</p>
    <div class="scenario-grid">
      <button v-for="scenario in scenarios" :key="scenario.id" type="button"
        :aria-pressed="selected === scenario.id" :class="{ selected: selected === scenario.id }"
        @click="emit('select', scenario)">
        <strong>{{ scenario.title }}</strong><span>{{ scenario.examples }}</span>
      </button>
    </div>
  </section>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { campusScenarios, type CampusScenario, type CampusScenarioId } from '@/config/knoworder/campus'
defineProps<{ selected?: CampusScenarioId }>()
const emit = defineEmits<{ select: [scenario: CampusScenario] }>()
const { locale } = useI18n()
const zh = computed(() => locale.value.startsWith('zh'))
const scenarios = computed(() => campusScenarios(locale.value))
</script>
<style scoped>
.campus-presets { margin-bottom: 24px; }
h4 { margin: 0 0 8px; font-size: 16px; }
p, span { color: var(--td-text-color-secondary); line-height: 1.6; font-size: 13px; }
.scenario-grid { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 12px; margin-top: 12px; }
button { text-align: left; background: var(--td-bg-color-container); color: var(--td-text-color-primary); border: 1px solid var(--td-component-border); border-radius: 10px; padding: 16px; cursor: pointer; font: inherit; }
button:hover, button.selected { border-color: var(--td-brand-color); background: var(--td-brand-color-light); }
button:focus-visible { outline: 2px solid var(--td-brand-color); outline-offset: 3px; }
strong, span { display: block; }
span { margin-top: 8px; }
@media (max-width: 640px) { .scenario-grid { grid-template-columns: 1fr; } }
</style>
