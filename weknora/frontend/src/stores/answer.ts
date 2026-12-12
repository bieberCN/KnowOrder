import { defineStore } from 'pinia'
import { ref } from 'vue'
import { examAPI } from '@/api/exams'
import { useExamStore } from './exam'

const DB_NAME = 'knoworder-exam-answers'
const DB_VERSION = 1
const STORE_NAME = 'answers'

interface AnswerRecord {
  questionId: string
  answer: any
  updatedAt: number
  synced: boolean
  examId: string
}

function debounce<T extends (...args: any[]) => any>(
  fn: T,
  delay: number,
  options: { maxWait?: number } = {}
): T & { cancel: () => void } {
  let timeoutId: ReturnType<typeof setTimeout> | null = null
  let maxWaitTimeoutId: ReturnType<typeof setTimeout> | null = null

  const debouncedFn = function(this: any, ...args: any[]) {
    if (timeoutId) clearTimeout(timeoutId)

    if (options.maxWait && !maxWaitTimeoutId) {
      maxWaitTimeoutId = setTimeout(() => {
        if (timeoutId) clearTimeout(timeoutId)
        fn.apply(this, args)
        maxWaitTimeoutId = null
      }, options.maxWait)
    }

    timeoutId = setTimeout(() => {
      if (maxWaitTimeoutId) {
        clearTimeout(maxWaitTimeoutId)
        maxWaitTimeoutId = null
      }
      fn.apply(this, args)
      timeoutId = null
    }, delay)
  } as T & { cancel: () => void }

  debouncedFn.cancel = () => {
    if (timeoutId) clearTimeout(timeoutId)
    if (maxWaitTimeoutId) clearTimeout(maxWaitTimeoutId)
    timeoutId = null
    maxWaitTimeoutId = null
  }

  return debouncedFn
}

export const useAnswerStore = defineStore('answer', () => {
  const answers = ref<Map<string, any>>(new Map())
  const lastSaveTime = ref<number>(0)
  const isSaving = ref(false)
  const saveQueue = ref<Set<string>>(new Set())
  const error = ref<string>('')

  let db: IDBDatabase | null = null

  async function initDB(): Promise<void> {
    return new Promise((resolve, reject) => {
      const request = indexedDB.open(DB_NAME, DB_VERSION)

      request.onerror = () => {
        console.error('IndexedDB open failed:', request.error)
        reject(request.error)
      }

      request.onsuccess = () => {
        db = request.result
        console.log('IndexedDB opened successfully')
        resolve()
      }

      request.onupgradeneeded = (event) => {
        const db = (event.target as IDBOpenDBRequest).result

        if (!db.objectStoreNames.contains(STORE_NAME)) {
          const objectStore = db.createObjectStore(STORE_NAME, { keyPath: 'questionId' })
          objectStore.createIndex('examId', 'examId', { unique: false })
          objectStore.createIndex('synced', 'synced', { unique: false })
        }
      }
    })
  }

  async function restoreFromLocal(examId: string): Promise<void> {
    if (!db) await initDB()

    return new Promise((resolve, reject) => {
      const transaction = db!.transaction([STORE_NAME], 'readonly')
      const objectStore = transaction.objectStore(STORE_NAME)
      const index = objectStore.index('examId')
      const request = index.getAll(examId)

      request.onsuccess = () => {
        const records = request.result as AnswerRecord[]

        for (const record of records) {
          answers.value.set(record.questionId, record.answer)

          if (!record.synced) {
            saveQueue.value.add(record.questionId)
          }
        }

        console.log(`Restored ${records.length} answers from IndexedDB`)

        if (saveQueue.value.size > 0) {
          debouncedSyncToServer()
        }

        resolve()
      }

      request.onerror = () => {
        console.error('Restore failed:', request.error)
        reject(request.error)
      }
    })
  }

  async function saveToLocal(
    examId: string,
    questionId: string,
    answer: any,
    synced: boolean
  ): Promise<void> {
    if (!db) await initDB()

    return new Promise((resolve, reject) => {
      const transaction = db!.transaction([STORE_NAME], 'readwrite')
      const objectStore = transaction.objectStore(STORE_NAME)

      const record: AnswerRecord = {
        questionId,
        answer,
        updatedAt: Date.now(),
        synced,
        examId
      }

      const request = objectStore.put(record)

      request.onsuccess = () => resolve()
      request.onerror = () => reject(request.error)
    })
  }

  async function updateAnswer(questionId: string, answer: any): Promise<void> {
    const examStore = useExamStore()
    const examId = examStore.examId

    if (!examId) return

    answers.value.set(questionId, answer)

    try {
      await saveToLocal(examId, questionId, answer, false)
    } catch (e) {
      console.error('Failed to save to IndexedDB:', e)
    }

    saveQueue.value.add(questionId)
    debouncedSyncToServer()
  }

  async function syncToServer(retryCount = 0): Promise<boolean> {
    if (saveQueue.value.size === 0) return true
    if (isSaving.value) return false

    const examStore = useExamStore()
    const examId = examStore.examId

    if (!examId || examStore.isSubmitted) return false

    isSaving.value = true
    error.value = ''

    try {
      const answersToSave: Record<string, any> = {}

      for (const questionId of saveQueue.value) {
        answersToSave[questionId] = answers.value.get(questionId)
      }

      await examAPI.saveAnswers(examId, answersToSave, false)

      for (const questionId of saveQueue.value) {
        await saveToLocal(examId, questionId, answers.value.get(questionId), true)
      }

      saveQueue.value.clear()
      lastSaveTime.value = Date.now()

      return true

    } catch (e: any) {
      error.value = e.message || '保存失败'

      if (retryCount < 3) {
        const delay = Math.pow(2, retryCount) * 1000
        await new Promise(resolve => setTimeout(resolve, delay))
        return syncToServer(retryCount + 1)
      }

      return false

    } finally {
      isSaving.value = false
    }
  }

  const debouncedSyncToServer = debounce(
    () => syncToServer(),
    500,
    { maxWait: 2000 }
  )

  async function manualSave(): Promise<boolean> {
    debouncedSyncToServer.cancel()
    return await syncToServer()
  }

  function getAllAnswers(): Record<string, any> {
    const result: Record<string, any> = {}
    for (const [questionId, answer] of answers.value.entries()) {
      result[questionId] = answer
    }
    return result
  }

  async function clearLocal(examId: string): Promise<void> {
    if (!db) return

    return new Promise((resolve, reject) => {
      const transaction = db!.transaction([STORE_NAME], 'readwrite')
      const objectStore = transaction.objectStore(STORE_NAME)
      const index = objectStore.index('examId')
      const request = index.openCursor(examId)

      request.onsuccess = (event) => {
        const cursor = (event.target as IDBRequest).result
        if (cursor) {
          cursor.delete()
          cursor.continue()
        } else {
          resolve()
        }
      }

      request.onerror = () => reject(request.error)
    })
  }

  function reset() {
    debouncedSyncToServer.cancel()
    answers.value.clear()
    saveQueue.value.clear()
    lastSaveTime.value = 0
    isSaving.value = false
    error.value = ''
  }

  initDB().catch(e => console.error('Init IndexedDB failed:', e))

  return {
    answers,
    lastSaveTime,
    isSaving,
    saveQueue,
    error,
    updateAnswer,
    manualSave,
    syncToServer,
    getAllAnswers,
    restoreFromLocal,
    clearLocal,
    reset
  }
})
