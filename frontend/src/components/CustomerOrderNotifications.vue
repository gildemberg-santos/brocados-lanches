<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import { ORDER_STATUS_LABELS, isOrderStatus } from '../features/admin-orders/orderStatus'
import { formatOrderDateTime } from '../features/admin-orders/format'
import { loadOrderAccessToken } from '../features/orders/orderAccessToken'
import { playNotificationSound } from '../features/orders/notificationSound'
import { fetchOrderHistory } from '../services/orders'
import { subscribeOrderEvents, type OrderEvent } from '../services/realtime'
import type { TrackedOrder } from '../types/order'
import StatusToast from './StatusToast.vue'

interface Notification {
  id: string
  message: string
}

const FINAL_STATUSES = new Set(['delivered', 'picked_up', 'cancelled'])
const REFRESH_INTERVAL_MS = 60_000

const route = useRoute()
const notification = ref<Notification | null>(null)
const seen = new Set<string>()
const knownStatus = new Map<string, string>()
const stops = new Map<string, () => void>()
let sequence = 0
let refreshTimer: ReturnType<typeof setInterval> | null = null
let refreshInFlight = false
let active = true

function isViewedOrder(publicId: string): boolean {
  return route.name === 'order' && String(route.params.publicId ?? '') === publicId
}

function notify(event: OrderEvent, status: string): void {
  const key = `${event.orderId ?? event.publicId ?? ''}|${status}|${event.updatedAt ?? ''}`
  if (seen.has(key)) return
  seen.add(key)
  const orderNumber = event.orderNumber ? ` #${event.orderNumber}` : ''
  const label = isOrderStatus(status) ? ORDER_STATUS_LABELS[status] : status
  const createdAt = event.createdAt ? formatOrderDateTime(event.createdAt) : ''
  const when = createdAt && createdAt !== '—' ? ` · realizado em ${createdAt}` : ''
  notification.value = {
    id: `${key}|${sequence++}`,
    message: `Pedido${orderNumber}${when}: ${label}`,
  }
  playNotificationSound()
}

function unsubscribe(publicId: string): void {
  const stop = stops.get(publicId)
  if (!stop) return
  stop()
  stops.delete(publicId)
}

function subscribe(publicId: string): void {
  if (stops.has(publicId) || isViewedOrder(publicId)) return
  const stop = subscribeOrderEvents(
    `/api/v1/orders/${encodeURIComponent(publicId)}/events`,
    (event) => {
      void handleEvent(publicId, event)
    },
  )
  stops.set(publicId, stop)
}

async function handleEvent(publicId: string, event: OrderEvent): Promise<void> {
  if (event.type !== 'order.updated' || !event.status) return
  if (event.publicId && event.publicId !== publicId) return
  if (isViewedOrder(publicId)) return

  const previous = knownStatus.get(publicId)
  if (previous === event.status) return

  knownStatus.set(publicId, event.status)
  notify(event, event.status)

  if (FINAL_STATUSES.has(event.status)) {
    unsubscribe(publicId)
    knownStatus.delete(publicId)
  }
}

function syncOpenOrders(orders: TrackedOrder[]): void {
  const openIds = new Set<string>()
  for (const order of orders) {
    if (!order.publicId || FINAL_STATUSES.has(order.status)) continue
    openIds.add(order.publicId)
    if (!knownStatus.has(order.publicId)) {
      knownStatus.set(order.publicId, order.status)
    }
    if (!isViewedOrder(order.publicId)) {
      subscribe(order.publicId)
    }
  }

  for (const publicId of [...stops.keys()]) {
    if (!openIds.has(publicId)) {
      unsubscribe(publicId)
      knownStatus.delete(publicId)
    }
  }
}

async function refreshOpenOrders(): Promise<void> {
  const token = loadOrderAccessToken()
  if (!token) {
    for (const publicId of [...stops.keys()]) unsubscribe(publicId)
    knownStatus.clear()
    return
  }
  if (refreshInFlight) return
  refreshInFlight = true
  try {
    const page = await fetchOrderHistory(token, { page: 1, pageSize: 20 })
    if (active) syncOpenOrders(page.data)
  } catch {
    // Falha silenciosa: a próxima navegação ou intervalo tenta novamente.
  } finally {
    refreshInFlight = false
  }
}

function dismiss(): void {
  notification.value = null
}

onMounted(() => {
  void refreshOpenOrders()
  refreshTimer = setInterval(() => {
    void refreshOpenOrders()
  }, REFRESH_INTERVAL_MS)
})

watch(
  () => route.fullPath,
  () => {
    // Ao sair da página de acompanhamento, o pedido volta a ser monitorado globalmente.
    for (const [publicId] of knownStatus) {
      if (isViewedOrder(publicId)) {
        unsubscribe(publicId)
      } else if (!FINAL_STATUSES.has(knownStatus.get(publicId) ?? '')) {
        subscribe(publicId)
      }
    }
    void refreshOpenOrders()
  },
)

onBeforeUnmount(() => {
  active = false
  if (refreshTimer !== null) {
    clearInterval(refreshTimer)
    refreshTimer = null
  }
  for (const publicId of [...stops.keys()]) unsubscribe(publicId)
})
</script>

<template>
  <StatusToast
    v-if="notification"
    :key="notification.id"
    :message="notification.message"
    @close="dismiss"
  />
</template>
