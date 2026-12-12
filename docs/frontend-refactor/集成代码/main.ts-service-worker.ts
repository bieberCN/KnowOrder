// ============================================
// 添加到 weknora/frontend/src/main.ts 末尾
// ============================================

// Service Worker 注册 (PWA 离线支持)
if ('serviceWorker' in navigator && import.meta.env.PROD) {
  window.addEventListener('load', () => {
    navigator.serviceWorker
      .register('/service-worker.js')
      .then((registration) => {
        console.log('✅ Service Worker registered:', registration.scope)

        // 监听更新
        registration.addEventListener('updatefound', () => {
          const newWorker = registration.installing
          newWorker?.addEventListener('statechange', () => {
            if (newWorker.state === 'installed' && navigator.serviceWorker.controller) {
              // 有新版本，提示用户刷新
              console.log('🔄 新版本可用')
              // 可选：显示提示
              // showUpdateNotification()
            }
          })
        })
      })
      .catch((error) => {
        console.error('❌ Service Worker registration failed:', error)
      })
  })
}
