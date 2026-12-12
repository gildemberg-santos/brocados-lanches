import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ADMIN_PEAK_VOLUME, playNotificationSound } from '../features/orders/notificationSound'
import { subscribeOrderEvents, type OrderEvent } from '../services/realtime'
import { useAdminRealtimeStore } from './adminRealtime'

vi.mock('../features/orders/notificationSound', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../features/orders/notificationSound')>()
  return { ...actual, playNotificationSound: vi.fn(() => true) }
})
vi.mock('../services/realtime', () => ({ subscribeOrderEvents: vi.fn(() => vi.fn()) }))

const mockedPlayNotificationSound = vi.mocked(playNotificationSound)
const mockedSubscribeOrderEvents = vi.mocked(subscribeOrderEvents)

function emit(event: OrderEvent): void {
  const handler = mockedSubscribeOrderEvents.mock.calls.at(-1)?.[1]
  if (!handler) throw new Error('canal de eventos não foi assinado')
  handler(event)
}

describe('useAdminRealtimeStore', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockedSubscribeOrderEvents.mockReturnValue(vi.fn())
    setActivePinia(createPinia())
  })

  it('abre uma única conexão e notifica mudanças reais de status', () => {
    const store = useAdminRealtimeStore()
    store.start()
    store.start()

    expect(mockedSubscribeOrderEvents).toHaveBeenCalledTimes(1)
    emit({ type: 'connected' })
    expect(store.notification).toBeNull()

    emit({
      type: 'order.updated',
      orderId: 'order-1',
      orderNumber: 99,
      status: 'ready',
      updatedAt: '2026-11-27T12:00:00Z',
    })

    expect(store.notification?.message).toBe('Pedido #99: Pronto')
    expect(mockedPlayNotificationSound).toHaveBeenCalledTimes(1)
    expect(mockedPlayNotificationSound).toHaveBeenCalledWith(ADMIN_PEAK_VOLUME)
  })

  it('inclui data e hora de realização na notificação quando disponível', () => {
    const store = useAdminRealtimeStore()
    store.start()

    emit({
      type: 'order.updated',
      orderId: 'order-1',
      orderNumber: 99,
      status: 'ready',
      createdAt: '2026-12-04T21:30:00Z',
      updatedAt: '2026-12-04T21:45:00Z',
    })

    expect(store.notification?.message).toBe(
      'Pedido #99 · realizado em 04/12/2026 às 18:30: Pronto',
    )
  })

  it('deduplica evento repetido e eco de ação local', () => {
    const store = useAdminRealtimeStore()
    store.start()
    const event: OrderEvent = {
      type: 'order.updated',
      orderId: 'order-1',
      orderNumber: 1042,
      status: 'confirmed',
      updatedAt: '2026-11-27T12:10:00Z',
    }

    store.announce(event)
    emit(event)

    expect(mockedPlayNotificationSound).toHaveBeenCalledTimes(1)
  })

  it('notifica novo pedido criado e deduplica repetição', () => {
    const store = useAdminRealtimeStore()
    store.start()

    const created: OrderEvent = {
      type: 'order.created',
      orderId: 'order-2',
      publicId: 'pub-2',
      orderNumber: 1043,
      status: 'pending',
      createdAt: '2026-12-04T21:30:00Z',
      updatedAt: '2026-12-04T21:30:00Z',
    }
    emit(created)
    emit(created)

    const message = store.notification?.message ?? ''
    expect(message).toContain('Novo pedido #')
    expect(message).toContain('1043')
    expect(message).toContain('realizado em 04/12/2026 às 18:30')
    expect(mockedPlayNotificationSound).toHaveBeenCalledTimes(1)
  })

  it('expõe lastEvent para views reagirem a criação e exclusão', () => {
    const store = useAdminRealtimeStore()
    const events: OrderEvent[] = []
    store.start()
    store.onEvent((event) => events.push(event))

    emit({
      type: 'order.created',
      orderId: 'order-2',
      orderNumber: 1043,
      status: 'pending',
      createdAt: '2026-12-04T21:30:00Z',
    })
    emit({ type: 'order.deleted', orderId: 'order-3', orderNumber: 1044 })

    expect(events.map((event) => event.type)).toEqual(['order.created', 'order.deleted'])
  })

  it('notifica exclusão de pedido com som', () => {
    const store = useAdminRealtimeStore()
    store.start()

    emit({ type: 'order.deleted', orderId: 'order-3', orderNumber: 1044 })

    expect(store.notification?.message).toBe(`Pedido #${1044} excluído`)
    expect(mockedPlayNotificationSound).toHaveBeenCalledTimes(1)
  })

  it('fecha a conexão apenas quando a última referência para', () => {
    const stop = vi.fn()
    mockedSubscribeOrderEvents.mockReturnValue(stop)
    const store = useAdminRealtimeStore()

    store.start()
    store.start()
    store.stop()
    expect(stop).not.toHaveBeenCalled()

    store.stop()
    expect(stop).toHaveBeenCalledTimes(1)
  })
})
