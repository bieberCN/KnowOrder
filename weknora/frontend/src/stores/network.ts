import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useNetworkStore = defineStore('network', () => {
  const isOnline = ref(navigator.onLine)
  const reconnecting = ref(false)
  const lastOnlineTime = ref<number>(Date.now())
  const offlineDuration = ref<number>(0)

  // 计算离线时长
  const offlineFor = computed(() => {
    if (isOnline.value) return 0
    return Date.now() - lastOnlineTime.value
  })

  function setOnline() {
    if (!isOnline.value) {
      console.log('Network online')
      reconnecting.value = true

      setTimeout(() => {
        reconnecting.value = false
      }, 2000)
    }

    isOnline.value = true
    lastOnlineTime.value = Date.now()
  }

  function setOffline() {
    if (isOnline.value) {
      console.log('Network offline')
      lastOnlineTime.value = Date.now()
    }

    isOnline.value = false
  }

  // 监听浏览器网络事件
  if (typeof window !== 'undefined') {
    window.addEventListener('online', setOnline)
    window.addEventListener('offline', setOffline)
  }

  return {
    isOnline,
    reconnecting,
    offlineFor,
    setOnline,
    setOffline
  }
})
