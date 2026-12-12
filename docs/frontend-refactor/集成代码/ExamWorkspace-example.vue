<!--
============================================
ExamWorkspace.vue 集成示例
基于 WeKnora 的考试页面改造
============================================
-->

<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next' // WeKnora 使用 TDesign

// 新的状态管理
import { useExamStore } from '@/stores/exam'
import { useAnswerStore } from '@/stores/answer'
import { useNetworkStatus } from '@/composables/useNetworkStatus'

const route = useRoute()
const examStore = useExamStore()
const answerStore = useAnswerStore()
const { isOnline, reconnecting } = useNetworkStatus()

// 页面状态
const loading = ref(false)
const autoSaving = ref(false)

// 格式化剩余时间
const timeRemainingText = computed(() => {
  const ms = examStore.timeRemaining
  if (ms <= 0) return '已超时'

  const hours = Math.floor(ms / 3600000)
  const minutes = Math.floor((ms % 3600000) / 60000)
  const seconds = Math.floor((ms % 60000) / 1000)

  if (hours > 0) {
    return `${hours}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`
  }
  return `${minutes}:${seconds.toString().padStart(2, '0')}`
})

// 保存状态文字
const saveStatusText = computed(() => {
  if (answerStore.isSaving) return '保存中...'
  if (answerStore.saveQueue.size > 0) return '等待保存...'
  if (answerStore.lastSaveTime) {
    const time = new Date(answerStore.lastSaveTime)
    return `最后保存: ${time.toLocaleTimeString()}`
  }
  return '未保存'
})

// 加载考试
onMounted(async () => {
  loading.value = true

  try {
    const examId = route.params.id as string

    // 1. 加载考试信息
    await examStore.loadExam(examId)

    // 2. 恢复本地答案（如果有）
    await answerStore.restoreFromLocal(examId)

    // 3. 如果还没开始，自动开始考试
    if (!examStore.isStarted && !examStore.isSubmitted) {
      await examStore.startExam(examId)
      MessagePlugin.success('考试已开始')
    }

  } catch (error: any) {
    MessagePlugin.error(error.message || '加载考试失败')
  } finally {
    loading.value = false
  }
})

// 答案变更处理
function handleAnswerChange(questionId: string, answer: any) {
  // 自动保存到 IndexedDB + 服务器
  answerStore.updateAnswer(questionId, answer)
}

// 手动保存
async function handleManualSave() {
  autoSaving.value = true

  try {
    const success = await answerStore.manualSave()
    if (success) {
      MessagePlugin.success('保存成功')
    } else {
      MessagePlugin.warning('保存失败，请检查网络')
    }
  } finally {
    autoSaving.value = false
  }
}

// 交卷
async function handleSubmit() {
  if (answerStore.saveQueue.size > 0) {
    MessagePlugin.warning('请等待答案保存完成')
    return
  }

  // 确认对话框
  const confirmed = await new Promise<boolean>((resolve) => {
    MessagePlugin.confirm({
      header: '确认交卷',
      body: '交卷后将无法修改答案，确定要交卷吗？',
      onConfirm: () => resolve(true),
      onCancel: () => resolve(false)
    })
  })

  if (!confirmed) return

  loading.value = true

  try {
    // 获取所有答案
    const answers = answerStore.getAllAnswers()

    // 提交考试
    await examStore.submitExam(answers)

    // 清理本地缓存
    await answerStore.clearLocal(examStore.examId)

    MessagePlugin.success('交卷成功')

    // 跳转到结果页面
    // router.push(`/exam/${examStore.examId}/result`)

  } catch (error: any) {
    MessagePlugin.error(error.message || '交卷失败')
  } finally {
    loading.value = false
  }
}

// 监听超时
watch(() => examStore.isTimeout, (timeout) => {
  if (timeout && !examStore.isSubmitted) {
    MessagePlugin.warning('考试时间已到，将自动交卷')

    // 5秒后自动交卷
    setTimeout(() => {
      if (!examStore.isSubmitted) {
        handleSubmit()
      }
    }, 5000)
  }
})

// 监听网络状态
watch(isOnline, (online) => {
  if (online && reconnecting.value) {
    MessagePlugin.info('网络已恢复，正在同步答案...')
  }
})

// 页面卸载前提示
onUnmounted(() => {
  if (!examStore.isSubmitted && answerStore.saveQueue.size > 0) {
    // 答案还未保存完成
    console.warn('答案未完全保存')
  }
})

// 防止意外关闭
window.addEventListener('beforeunload', (e) => {
  if (!examStore.isSubmitted && examStore.isStarted) {
    e.preventDefault()
    e.returnValue = ''
  }
})
</script>

<template>
  <div class="exam-workspace">
    <!-- 加载状态 -->
    <t-loading v-if="loading" fullscreen text="加载中..." />

    <!-- 顶部栏 -->
    <div class="exam-header">
      <div class="exam-info">
        <h2>{{ examStore.examInfo?.title }}</h2>
        <span class="exam-meta">
          共 {{ examStore.examInfo?.questions?.length || 0 }} 题
        </span>
      </div>

      <!-- 倒计时 -->
      <div class="timer" :class="{ 'timer-warning': examStore.timeRemaining < 300000 }">
        <t-icon name="time" />
        {{ timeRemainingText }}
      </div>
    </div>

    <!-- 网络状态提示 -->
    <t-alert v-if="!isOnline" theme="warning" class="network-alert">
      <template #icon><t-icon name="wifi-off" /></template>
      网络已断开，答案已保存在本地，恢复后将自动同步
    </t-alert>

    <t-alert v-if="reconnecting" theme="info" class="network-alert">
      <template #icon><t-icon name="loading" /></template>
      网络已恢复，正在同步答案...
    </t-alert>

    <!-- 保存状态 -->
    <div class="save-status">
      <div class="status-text">
        <t-icon :name="answerStore.isSaving ? 'loading' : 'check-circle'" />
        {{ saveStatusText }}
      </div>

      <t-button
        theme="default"
        size="small"
        :loading="autoSaving"
        @click="handleManualSave"
      >
        手动保存
      </t-button>
    </div>

    <!-- 题目列表 -->
    <div class="questions-container">
      <div
        v-for="(question, index) in examStore.examInfo?.questions"
        :key="question.id"
        class="question-card"
      >
        <!-- 题号和分值 -->
        <div class="question-header">
          <span class="question-number">{{ index + 1 }}.</span>
          <span class="question-type">{{ question.kind }}</span>
          <span class="question-points">{{ question.points }}分</span>
        </div>

        <!-- 题目内容 -->
        <div class="question-prompt" v-html="question.prompt" />

        <!-- 答案输入区域 (根据题型不同) -->
        <div class="answer-area">
          <!-- 单选题 -->
          <t-radio-group
            v-if="question.kind === 'single'"
            :value="answerStore.answers.get(question.id)"
            @change="(val) => handleAnswerChange(question.id, val)"
          >
            <t-radio
              v-for="(option, idx) in question.options"
              :key="idx"
              :value="String.fromCharCode(65 + idx)"
            >
              {{ String.fromCharCode(65 + idx) }}. {{ option }}
            </t-radio>
          </t-radio-group>

          <!-- 多选题 -->
          <t-checkbox-group
            v-else-if="question.kind === 'multiple'"
            :value="answerStore.answers.get(question.id) || []"
            @change="(val) => handleAnswerChange(question.id, val)"
          >
            <t-checkbox
              v-for="(option, idx) in question.options"
              :key="idx"
              :value="String.fromCharCode(65 + idx)"
            >
              {{ String.fromCharCode(65 + idx) }}. {{ option }}
            </t-checkbox>
          </t-checkbox-group>

          <!-- 简答题 -->
          <t-textarea
            v-else-if="question.kind === 'short'"
            :value="answerStore.answers.get(question.id)"
            @change="(val) => handleAnswerChange(question.id, val)"
            placeholder="请输入答案..."
            :autosize="{ minRows: 4, maxRows: 10 }"
          />
        </div>
      </div>
    </div>

    <!-- 底部操作栏 -->
    <div class="exam-footer">
      <t-space>
        <t-button
          theme="primary"
          size="large"
          :loading="examStore.isSubmitting"
          :disabled="examStore.isSubmitted"
          @click="handleSubmit"
        >
          {{ examStore.isSubmitting ? '提交中...' : '交卷' }}
        </t-button>

        <t-button
          theme="default"
          size="large"
          @click="handleManualSave"
        >
          保存草稿
        </t-button>
      </t-space>
    </div>
  </div>
</template>

<style scoped lang="less">
.exam-workspace {
  max-width: 1200px;
  margin: 0 auto;
  padding: 20px;
}

.exam-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  background: white;
  border-radius: 8px;
  margin-bottom: 20px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
}

.timer {
  font-size: 24px;
  font-weight: bold;
  color: #0052d9;
  display: flex;
  align-items: center;
  gap: 8px;

  &.timer-warning {
    color: #e37318;
    animation: pulse 1s infinite;
  }
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.6; }
}

.network-alert {
  margin-bottom: 16px;
}

.save-status {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 20px;
  background: #f3f3f3;
  border-radius: 4px;
  margin-bottom: 20px;

  .status-text {
    display: flex;
    align-items: center;
    gap: 8px;
    color: #666;
  }
}

.questions-container {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.question-card {
  background: white;
  border-radius: 8px;
  padding: 24px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.1);
}

.question-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 16px;

  .question-number {
    font-size: 18px;
    font-weight: bold;
  }

  .question-type {
    padding: 2px 8px;
    background: #e8f2ff;
    color: #0052d9;
    border-radius: 4px;
    font-size: 12px;
  }

  .question-points {
    margin-left: auto;
    color: #e37318;
    font-weight: bold;
  }
}

.question-prompt {
  margin-bottom: 16px;
  line-height: 1.6;
  font-size: 16px;
}

.answer-area {
  margin-top: 16px;
}

.exam-footer {
  position: sticky;
  bottom: 0;
  background: white;
  padding: 20px;
  border-top: 1px solid #e8e8e8;
  display: flex;
  justify-content: center;
  margin-top: 40px;
}
</style>
