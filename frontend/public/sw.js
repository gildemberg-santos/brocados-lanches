/* Service worker da Brocados: recebe Web Push e abre o pedido/painel.
 * Não faz cache de API para não servir preço, disponibilidade ou status desatualizados. */

self.addEventListener('install', (event) => {
  event.waitUntil(self.skipWaiting())
})

self.addEventListener('activate', (event) => {
  event.waitUntil(self.clients.claim())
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
