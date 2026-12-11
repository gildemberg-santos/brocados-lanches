/* Service worker da Brocados: recebe Web Push e abre o pedido/painel.
 * Handler de fetch mínimo para instalabilidade/offline básico: nunca cacheia
 * /api/ (preço, disponibilidade, status e PII vêm sempre do servidor). */

const CACHE_NAME = 'brocados-pwa-v2'
const APP_SHELL = ['/', '/index.html', '/manifest.webmanifest', '/icons/icon-192.png', '/icons/icon-512.png', '/icons/icon-maskable-512.png', '/icons/logo.svg']

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(CACHE_NAME)
      .then((cache) => cache.addAll(APP_SHELL).catch(() => undefined))
      .then(() => self.skipWaiting()),
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((key) => key !== CACHE_NAME).map((key) => caches.delete(key))))
      .then(() => self.clients.claim()),
  )
})

function shouldBypassCache(request, url) {
  if (request.method !== 'GET') return true
  if (url.origin !== self.location.origin) return true
  if (url.pathname === '/sw.js') return true
  // Nunca cachear API/WebSocket upgrade paths: dados de pedido podem conter PII
  // e preço/disponibilidade precisam ser atuais.
  if (url.pathname === '/api' || url.pathname.startsWith('/api/')) return true
  return false
}

async function networkFirst(request, fallbackUrl) {
  const cache = await caches.open(CACHE_NAME)
  try {
    const response = await fetch(request)
    if (response && response.ok) {
      cache.put(request, response.clone()).catch(() => undefined)
    }
    return response
  } catch {
    const cached = await cache.match(request)
    if (cached) return cached
    if (fallbackUrl) {
      const fallback = await cache.match(fallbackUrl)
      if (fallback) return fallback
    }
    throw new Error('offline')
  }
}

self.addEventListener('fetch', (event) => {
  const request = event.request
  const url = new URL(request.url)
  if (shouldBypassCache(request, url)) return

  if (request.mode === 'navigate') {
    event.respondWith(networkFirst(request, '/index.html'))
    return
  }

  event.respondWith(networkFirst(request))
})

function parsePushData(event) {
  if (!event.data) return {}
  try {
    return event.data.json()
  } catch {
    return { body: event.data.text() }
  }
}

self.addEventListener('push', (event) => {
  const data = parsePushData(event)
  const title = typeof data.title === 'string' && data.title ? data.title : 'Brocados Lanches'
  const body = typeof data.body === 'string' ? data.body : 'Atualização do pedido.'
  const url = typeof data.url === 'string' && data.url.startsWith('/') ? data.url : '/'
  const tag = typeof data.tag === 'string' && data.tag ? data.tag : 'brocados-order'

  event.waitUntil(
    self.registration.showNotification(title, {
      body,
      tag,
      icon: '/icons/icon-192.png',
      badge: '/icons/icon-192.png',
      data: { url },
      renotify: true,
      silent: false,
    }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const url =
    event.notification && event.notification.data && typeof event.notification.data.url === 'string'
      ? event.notification.data.url
      : '/'

  event.waitUntil(
    self.clients.matchAll({ type: 'window', includeUncontrolled: true }).then((clients) => {
      for (const client of clients) {
        if ('focus' in client) {
          const clientUrl = new URL(client.url)
          if (clientUrl.pathname === url || clientUrl.pathname + clientUrl.search === url) {
            return client.focus()
          }
        }
      }
      for (const client of clients) {
        if ('focus' in client && 'navigate' in client) {
          return client.focus().then(() => client.navigate(url))
        }
      }
      if (self.clients.openWindow) {
        return self.clients.openWindow(url)
      }
      return undefined
    }),
  )
})
