import { ref, onMounted, onUnmounted } from 'vue'
import { useNetworkStore } from '@/stores/network'
import { useAnswerStore } from '@/stores/answer'

export function useNetworkStatus() {
  const networkStore = useNetworkStore()
  const answerStore = useAnswerStore()

  const isOnline = ref(navigator.onLine)

  function handleOnline() {
    isOnline.value = true
    networkStore.setOnline()

    // 网络恢复后，同步未保存的答案
    if (answerStore.saveQueue.size > 0) {
      console.log('Network restored, syncing answers...')
      answerStore.syncToServer()
    }
  }

  function handleOffline() {
    isOnline.value = false
    networkStore.setOffline()
  }

  onMounted(() => {
    window.addEventListener('online', handleOnline)
    window.addEventListener('offline', handleOffline)
  })

  onUnmounted(() => {
    window.removeEventListener('online', handleOnline)
    window.removeEventListener('offline', handleOffline)
  })

  return {
    isOnline,
    reconnecting: networkStore.reconnecting
  }
}
