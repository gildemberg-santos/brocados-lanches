import { deleteJson, get, postNoContent } from './http'

type PushKeyResponse = {
  data: {
    publicKey: string
    enabled: boolean
  }
}

export type PushSubscriptionPayload = {
  endpoint: string
  keys: {
    p256dh: string
    auth: string
  }
}

function urlBase64ToUint8Array(base64String: string): Uint8Array {
  const padding = '='.repeat((4 - (base64String.length % 4)) % 4)
  const base64 = (base64String + padding).replace(/-/g, '+').replace(/_/g, '/')
  const raw = window.atob(base64)
  const output = new Uint8Array(raw.length)
  for (let i = 0; i < raw.length; i += 1) {
    output[i] = raw.charCodeAt(i)
  }
  return output
}

export function supportsPush(): boolean {
  return (
    typeof window !== 'undefined' &&
    'serviceWorker' in navigator &&
    'PushManager' in window &&
    'Notification' in window
  )
}

export async function registerServiceWorker(): Promise<ServiceWorkerRegistration | null> {
  if (!('serviceWorker' in navigator)) return null
  try {
    return await navigator.serviceWorker.register('/sw.js', { scope: '/' })
  } catch {
    return null
  }
}

export async function fetchPushPublicKey(): Promise<{ publicKey: string; enabled: boolean }> {
  const response = await get<PushKeyResponse>('/api/v1/push/public-key')
  return response.data
}

export async function requestNotificationPermission(): Promise<
  NotificationPermission | 'unsupported'
> {
  if (typeof window === 'undefined' || !('Notification' in window)) return 'unsupported'
  if (Notification.permission === 'granted') return 'granted'
  try {
    return await Notification.requestPermission()
  } catch {
    return Notification.permission
  }
}

export function notificationPermission(): NotificationPermission | 'unsupported' {
  if (typeof window === 'undefined' || !('Notification' in window)) return 'unsupported'
  return Notification.permission
}

export async function subscribeBrowserPush(
  publicKey: string,
): Promise<PushSubscriptionPayload | null> {
  if (!supportsPush()) return null
  const registration = await registerServiceWorker()
  if (!registration) return null

  const permission = await requestNotificationPermission()
  if (permission !== 'granted') return null

  const existing = await registration.pushManager.getSubscription()
  const subscription =
    existing ??
    (await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: urlBase64ToUint8Array(publicKey) as BufferSource,
    }))

  const json = subscription.toJSON()
  if (!json.endpoint || !json.keys?.p256dh || !json.keys?.auth) return null
  return {
    endpoint: json.endpoint,
    keys: {
      p256dh: json.keys.p256dh,
      auth: json.keys.auth,
    },
  }
}

export async function unsubscribeBrowserPush(): Promise<PushSubscriptionPayload | null> {
  if (!supportsPush()) return null
  const registration = await navigator.serviceWorker.ready
  const subscription = await registration.pushManager.getSubscription()
  if (!subscription) return null
  const json = subscription.toJSON()
  const payload =
    json.endpoint && json.keys?.p256dh && json.keys?.auth
      ? {
          endpoint: json.endpoint,
          keys: { p256dh: json.keys.p256dh, auth: json.keys.auth },
        }
      : null
  await subscription.unsubscribe()
  return payload
}

export async function saveAdminPushSubscription(payload: PushSubscriptionPayload): Promise<void> {
  await postNoContent('/api/v1/admin/push/subscriptions', payload)
}

export async function removeAdminPushSubscription(payload: PushSubscriptionPayload): Promise<void> {
  await deleteJson('/api/v1/admin/push/subscriptions', payload)
}

export async function savePublicPushSubscription(
  token: string,
  payload: PushSubscriptionPayload,
): Promise<void> {
  await postNoContent('/api/v1/push/subscriptions', payload, {
    headers: { Authorization: `Bearer ${token}` },
  })
}

export async function removePublicPushSubscription(
  token: string,
  payload: PushSubscriptionPayload,
): Promise<void> {
  await deleteJson('/api/v1/push/subscriptions', payload, {
    headers: { Authorization: `Bearer ${token}` },
  })
}
