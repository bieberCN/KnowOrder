import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { examAPI, type Exam, type Attempt } from '@/api/exams'

export const useExamStore = defineStore('exam', () => {
  // 状态
  const examId = ref<string>('')
  const examInfo = ref<Exam | null>(null)
  const attempt = ref<Attempt | null>(null)
  const serverStartTime = ref<number>(0)
  const serverDeadline = ref<number>(0)
  const localStartTime = ref<number>(0)
  const isSubmitting = ref(false)
  const isLoading = ref(false)
  const error = ref<string>('')

  // 计算属性
  const timeRemaining = computed(() => {
    if (!serverStartTime.value || !serverDeadline.value) return 0

    const now = Date.now()
    const elapsed = now - localStartTime.value
    const serverNow = serverStartTime.value + elapsed
    return Math.max(0, serverDeadline.value - serverNow)
  })

  const isTimeout = computed(() => timeRemaining.value <= 0)
  const isStarted = computed(() => !!attempt.value?.started_at)
  const isSubmitted = computed(() => attempt.value?.state === 'submitted')

  // Actions
  async function loadExam(id: string) {
    examId.value = id
    isLoading.value = true
    error.value = ''

    try {
      const response = await examAPI.detail(id)
      examInfo.value = response.exam
      attempt.value = response.attempt || null

      if (response.server_time) {
        const serverTime = new Date(response.server_time).getTime()
        localStartTime.value = Date.now()
        serverStartTime.value = serverTime

        if (attempt.value?.deadline_at) {
          serverDeadline.value = new Date(attempt.value.deadline_at).getTime()
        }
      }

      return response
    } catch (e: any) {
      error.value = e.message || '加载考试失败'
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function startExam(id: string) {
    if (isStarted.value) return

    isLoading.value = true
    error.value = ''

    try {
      const response = await examAPI.start(id)

      if (response.started_at) {
        const serverTime = new Date(response.server_time || Date.now()).getTime()
        localStartTime.value = Date.now()
        serverStartTime.value = serverTime

        if (response.deadline_at) {
          serverDeadline.value = new Date(response.deadline_at).getTime()
        }

        if (attempt.value) {
          attempt.value.started_at = response.started_at
          attempt.value.deadline_at = response.deadline_at
        }
      }

      startTimeSyncInterval()

      return response
    } catch (e: any) {
      error.value = e.message || '开始考试失败'
      throw e
    } finally {
      isLoading.value = false
    }
  }

  async function submitExam(answers: Record<string, string>, force = false) {
    if (isSubmitting.value) return
    if (isSubmitted.value && !force) return

    isSubmitting.value = true
    error.value = ''

    try {
      const response = await examAPI.saveAnswers(examId.value, answers, true)

      if (attempt.value) {
        attempt.value.state = 'submitted'
        attempt.value.submitted_at = new Date().toISOString()
        attempt.value.answers = answers
      }

      stopTimeSyncInterval()

      return response
    } catch (e: any) {
      error.value = e.message || '提交失败'
      throw e
    } finally {
      isSubmitting.value = false
    }
  }

  // 时间同步
  let timeSyncInterval: ReturnType<typeof setInterval> | null = null

  function startTimeSyncInterval() {
    if (timeSyncInterval) return

    timeSyncInterval = setInterval(async () => {
      try {
        const response = await examAPI.detail(examId.value)

        if (response.server_time) {
          const serverTime = new Date(response.server_time).getTime()

          const expectedServerTime = serverStartTime.value + (Date.now() - localStartTime.value)
          const timeDiff = Math.abs(serverTime - expectedServerTime)

          if (timeDiff > 60000) {
            console.warn('Time manipulation detected, syncing with server')
            serverStartTime.value = serverTime
            localStartTime.value = Date.now()
          }
        }
      } catch (e) {
        console.error('Time sync failed:', e)
      }
    }, 30000)
  }

  function stopTimeSyncInterval() {
    if (timeSyncInterval) {
      clearInterval(timeSyncInterval)
      timeSyncInterval = null
    }
  }

  function reset() {
    examId.value = ''
    examInfo.value = null
    attempt.value = null
    serverStartTime.value = 0
    serverDeadline.value = 0
    localStartTime.value = 0
    isSubmitting.value = false
    isLoading.value = false
    error.value = ''
    stopTimeSyncInterval()
  }

  return {
    examId,
    examInfo,
    attempt,
    isSubmitting,
    isLoading,
    error,
    timeRemaining,
    isTimeout,
    isStarted,
    isSubmitted,
    loadExam,
    startExam,
    submitExam,
    reset
  }
})
