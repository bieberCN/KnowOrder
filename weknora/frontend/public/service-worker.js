const CACHE_NAME = 'knoworder-campus-redesign-20261213-r2'
const OFFLINE_CACHE = 'knoworder-offline-v1'

const STATIC_ASSETS = [
  '/',
  '/platform/campus',
  '/manifest.json'
]

// 安装 Service Worker
self.addEventListener('install', (event) => {
  console.log('[SW] Installing...')

  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => {
      return cache.addAll(STATIC_ASSETS).catch(err => {
        console.error('[SW] Failed to cache assets:', err)
      })
    })
  )

  self.skipWaiting()
})

// 激活 Service Worker
self.addEventListener('activate', (event) => {
  console.log('[SW] Activating...')

  event.waitUntil(
    caches.keys().then((cacheNames) => {
      return Promise.all(
        cacheNames.map((cacheName) => {
          if (cacheName !== CACHE_NAME && cacheName !== OFFLINE_CACHE) {
            console.log('[SW] Deleting old cache:', cacheName)
            return caches.delete(cacheName)
          }
        })
      )
    })
  )

  self.clients.claim()
})

// 拦截网络请求
self.addEventListener('fetch', (event) => {
  const { request } = event
  const url = new URL(request.url)

  // API 请求: 网络优先
  if (url.pathname.startsWith('/api/')) {
    event.respondWith(
      fetch(request)
        .then((response) => {
          // 保存答案成功
          if (url.pathname.includes('/save') || url.pathname.includes('/submit')) {
            console.log('[SW] Answer saved successfully')
          }
          return response
        })
        .catch((error) => {
          console.error('[SW] API request failed:', error)

          // 答案保存失败，加入离线队列
          if (url.pathname.includes('/save') && request.method === 'POST') {
            return queueOfflineRequest(request)
          }

          return new Response(
            JSON.stringify({ error: 'Network unavailable', offline: true }),
            {
              status: 503,
              headers: { 'Content-Type': 'application/json' }
            }
          )
        })
    )
    return
  }

  // Prefer the current published HTML; use cached navigation only offline.
  if (request.mode === 'navigate') {
    event.respondWith(fetch(request).then(response => {
      if (response.ok) {
        const copy = response.clone()
        caches.open(CACHE_NAME).then(cache => cache.put(request, copy))
      }
      return response
    }).catch(async () => (await caches.match(request)) || (await caches.match('/')) || new Response('网络不可用，请连接网络后重试', {status: 503})))
    return
  }

  // 静态资源: 缓存优先
  event.respondWith(
    caches.match(request).then((cachedResponse) => {
      if (cachedResponse) {
        return cachedResponse
      }

      return fetch(request).then((response) => {
        // 缓存成功的 GET 请求
        if (request.method === 'GET' && response.status === 200) {
          const responseToCache = response.clone()
          caches.open(CACHE_NAME).then((cache) => {
            cache.put(request, responseToCache)
          })
        }
        return response
      })
    })
  )
})

// 离线请求队列
async function queueOfflineRequest(request) {
  const cache = await caches.open(OFFLINE_CACHE)

  const body = await request.clone().text()

  const queueItem = {
    url: request.url,
    method: request.method,
    headers: Object.fromEntries(request.headers.entries()),
    body: body,
    timestamp: Date.now()
  }

  await cache.put(
    new Request(`offline-queue-${Date.now()}`),
    new Response(JSON.stringify(queueItem))
  )

  console.log('[SW] Queued offline request')

  return new Response(
    JSON.stringify({
      queued: true,
      message: '答案已保存到本地，网络恢复后自动同步'
    }),
    {
      status: 202,
      headers: { 'Content-Type': 'application/json' }
    }
  )
}

// 后台同步
self.addEventListener('sync', (event) => {
  if (event.tag === 'sync-answers') {
    event.waitUntil(syncOfflineQueue())
  }
})

async function syncOfflineQueue() {
  const cache = await caches.open(OFFLINE_CACHE)
  const requests = await cache.keys()

  for (const request of requests) {
    try {
      const response = await cache.match(request)
      const queueItem = await response.json()

      await fetch(queueItem.url, {
        method: queueItem.method,
        headers: queueItem.headers,
        body: queueItem.body
      })

      await cache.delete(request)
      console.log('[SW] Synced offline request')

    } catch (error) {
      console.error('[SW] Failed to sync:', error)
    }
  }
}
