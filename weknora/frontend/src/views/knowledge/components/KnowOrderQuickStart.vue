<template>
  <details class="quick-start" :open="expanded">
    <summary>{{ t('title') }}</summary>
    <p>{{ t('intro') }}</p>
    <ol>
      <li>
        <strong>{{ t('modelsTitle') }}</strong>
        <p>{{ t('modelsHelp') }}</p>
        <t-button variant="outline" @click="router.push({ path: '/platform/settings', query: { section: 'models' } })">
          {{ t('modelsAction') }}
        </t-button>
      </li>
      <li>
        <strong>{{ t('libraryTitle') }}</strong>
        <p>{{ t('libraryHelp') }}</p>
        <t-button v-if="canCreate" theme="primary" @click="emit('create')">{{ t('libraryAction') }}</t-button>
        <p v-else>{{ t('permissionHelp') }}</p>
      </li>
      <li>
        <strong>{{ t('filesTitle') }}</strong>
        <p>{{ t('filesHelp') }}</p>
      </li>
    </ol>
  </details>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'

defineProps<{ expanded: boolean; canCreate: boolean }>()
const emit = defineEmits<{ create: [] }>()
const router = useRouter()
const { t } = useI18n({
  useScope: 'local',
  fallbackLocale: 'en-US',
  messages: {
    'zh-CN': {
      title: '开始使用 KnowOrder · 知序',
      intro: '从一门课程、一个课题或一份校园办事资料开始，建立有来源的高校知识库。',
      modelsTitle: '配置 AI 模型',
      modelsHelp: '聊天模型负责回答，Embedding 模型负责语义检索，需要分别配置并测试。团队成员可查看可用模型；新增模型请联系管理员。密钥只在模型设置中填写。',
      modelsAction: '查看模型设置',
      libraryTitle: '创建知识库',
      libraryHelp: '选择课程学习、科研文献或校务指南模板，修改名称与用途，使用已配置的模型。模板不会改变资料权限。',
      libraryAction: '创建知识库',
      permissionHelp: '创建知识库需要贡献者或更高权限，请联系空间管理员。',
      filesTitle: '导入资料并验证',
      filesHelp: '打开知识库上传一份文档，等待解析完成，再围绕原文提问并检查引用。文件夹自动分类与整理预览正在开发，当前请使用已有文件上传入口。',
    },
    'en-US': {
      title: 'Get started with KnowOrder',
      intro: 'Start with a course, research topic or campus guide and build a source-backed university library.',
      modelsTitle: 'Configure AI models',
      modelsHelp: 'Chat models answer questions; embedding models enable semantic search. Configure and test each separately. Members can view available models; ask an administrator to add one. Enter keys only in model settings.',
      modelsAction: 'View model settings',
      libraryTitle: 'Create a knowledge base',
      libraryHelp: 'Choose a course, research or campus guidance template. Edit its name and purpose and select configured models. Templates do not change access permissions.',
      libraryAction: 'Create knowledge base',
      permissionHelp: 'Creating a knowledge base requires contributor access or above. Contact your workspace administrator.',
      filesTitle: 'Import and verify',
      filesHelp: 'Open the knowledge base, upload one document and wait for parsing. Ask a question about it and check the citations. Automatic folder classification and review are in development; use the existing file upload entry for now.',
    },
  },
})
</script>

<style scoped>
.quick-start {
  margin-bottom: 20px;
  padding: 20px;
  border: 1px solid var(--td-component-border);
  border-radius: 12px;
  background: var(--td-bg-color-container);
  color: var(--td-text-color-primary);
}
summary { cursor: pointer; font-size: 18px; font-weight: 600; }
p { color: var(--td-text-color-secondary); line-height: 1.7; margin: 10px 0; }
ol { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 28px; padding-left: 24px; }
li { padding-left: 4px; }
@media (max-width: 900px) { ol { grid-template-columns: 1fr; gap: 18px; } }
</style>
