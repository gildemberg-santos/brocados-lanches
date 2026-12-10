import { defineStore } from 'pinia'
import { ref, shallowRef, watch } from 'vue'

import { ORDER_STATUS_LABELS, isOrderStatus } from '../features/admin-orders/orderStatus'
import { formatOrderDateTime } from '../features/admin-orders/format'
import { playNotificationSound } from '../features/orders/notificationSound'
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

  function notify(event: OrderEvent): void {
    const isCreated = event.type === 'order.created'
    const isUpdated = event.type === 'order.updated'
    if ((!isCreated && !isUpdated) || !event.status) return

    const key = isCreated
      ? `created|${event.orderId ?? event.publicId ?? ''}|${event.createdAt ?? ''}`
      : `updated|${event.orderId ?? event.publicId ?? ''}|${event.status}|${event.updatedAt ?? ''}`
    if (seen.has(key)) return
    seen.add(key)

    const orderNumber = event.orderNumber ? ` #${event.orderNumber}` : ''
    const status = isOrderStatus(event.status) ? ORDER_STATUS_LABELS[event.status] : event.status
    const createdAt = event.createdAt ? formatOrderDateTime(event.createdAt) : ''
    const when = createdAt && createdAt !== '—' ? ` · realizado em ${createdAt}` : ''

    notification.value = {
      id: `${key}|${sequence++}`,
      message: isCreated
        ? `Novo pedido${orderNumber}${when}`
        : `Pedido${orderNumber}${when}: ${status}`,
    }
    playNotificationSound()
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
