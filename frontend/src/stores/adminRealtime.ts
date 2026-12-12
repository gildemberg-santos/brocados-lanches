import { defineStore } from 'pinia'
import { ref, shallowRef, watch } from 'vue'

import { ORDER_STATUS_LABELS, isOrderStatus } from '../features/admin-orders/orderStatus'
import { formatOrderDateTime } from '../features/admin-orders/format'
import { ADMIN_PEAK_VOLUME, playNotificationSound } from '../features/orders/notificationSound'
import {
  subscribeOrderEvents,
  type OrderEvent,
  type OrderEventConnectionStatus,
} from '../services/realtime'

export interface AdminStatusNotification {
  id: string
  message: string
}

/**
 * Conexão WebSocket única do painel administrativo. O AdminShell a inicia ao
 * montar e a encerra ao desmontar; as views reagem a `lastEvent` sem abrir
 * canais próprios.
 */
export const useAdminRealtimeStore = defineStore('adminRealtime', () => {
  const connectionStatus = ref<OrderEventConnectionStatus>('connecting')
  const notification = ref<AdminStatusNotification | null>(null)
  const lastEvent = shallowRef<OrderEvent | null>(null)
  const seen = new Set<string>()
  let sequence = 0
  let stopEvents: (() => void) | null = null
  let refs = 0

  function showNotification(message: string, dedupeKey: string): void {
    if (!dedupeKey || seen.has(dedupeKey)) return
    seen.add(dedupeKey)
    notification.value = { id: `${dedupeKey}|${sequence++}`, message }
    playNotificationSound(ADMIN_PEAK_VOLUME)
  }

  function notify(event: OrderEvent): void {
    const isCreated = event.type === 'order.created'
    const isUpdated = event.type === 'order.updated'
    const isDeleted = event.type === 'order.deleted'
    if (!isCreated && !isUpdated && !isDeleted) return
    if ((isCreated || isUpdated) && !event.status) return

    const orderId = event.orderId ?? event.publicId ?? ''
    const key = isCreated
      ? `created|${orderId}|${event.createdAt ?? ''}`
      : isDeleted
        ? `deleted|${orderId}`
        : `updated|${orderId}|${event.status ?? ''}|${event.updatedAt ?? ''}`

    const orderNumber = event.orderNumber ? ` #${event.orderNumber}` : ''
    const status =
      event.status && isOrderStatus(event.status)
        ? ORDER_STATUS_LABELS[event.status]
        : (event.status ?? '')
    const createdAt = event.createdAt ? formatOrderDateTime(event.createdAt) : ''
    const when = createdAt && createdAt !== '—' ? ` · realizado em ${createdAt}` : ''

    const message = isCreated
      ? `Novo pedido${orderNumber}${when}`
      : isDeleted
        ? `Pedido${orderNumber} excluído`
        : `Pedido${orderNumber}${when}: ${status}`

    showNotification(message, key)
  }

  /** Anuncia uma ação local e deduplica o eco que chega pelo WebSocket. */
  function announce(event: OrderEvent): void {
    notify(event)
  }

  function dismiss(): void {
    notification.value = null
  }

  function start(): void {
    refs += 1
    if (stopEvents) return
    stopEvents = subscribeOrderEvents(
      '/api/v1/admin/orders/events',
      (event) => {
        lastEvent.value = event
        notify(event)
      },
      { onStatus: (status) => (connectionStatus.value = status) },
    )
  }

  function stop(): void {
    refs = Math.max(0, refs - 1)
    if (refs > 0) return
    stopEvents?.()
    stopEvents = null
    connectionStatus.value = 'connecting'
  }

  /** Registra um callback para eventos relevantes; devolve função de limpeza. */
  function onEvent(handler: (event: OrderEvent) => void): () => void {
    return watch(
      lastEvent,
      (event) => {
        if (event) handler(event)
      },
      { flush: 'sync' },
    )
  }

  return { connectionStatus, notification, lastEvent, start, stop, onEvent, announce, dismiss }
})
