import { flushPromises, mount } from '@vue/test-utils'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { playNotificationSound } from '../features/orders/notificationSound'
import { loadOrderAccessToken } from '../features/orders/orderAccessToken'
import { fetchOrderHistory } from '../services/orders'
import { subscribeOrderEvents, type OrderEvent } from '../services/realtime'
import CustomerOrderNotifications from './CustomerOrderNotifications.vue'

vi.mock('../features/orders/notificationSound', () => ({
  playNotificationSound: vi.fn(() => true),
}))
vi.mock('../features/orders/orderAccessToken', () => ({
  loadOrderAccessToken: vi.fn(),
}))
vi.mock('../services/orders', () => ({
  fetchOrderHistory: vi.fn(),
}))
vi.mock('../services/realtime', () => ({ subscribeOrderEvents: vi.fn(() => vi.fn()) }))

const mockedPlayNotificationSound = vi.mocked(playNotificationSound)
const mockedLoadOrderAccessToken = vi.mocked(loadOrderAccessToken)
const mockedFetchOrderHistory = vi.mocked(fetchOrderHistory)
const mockedSubscribeOrderEvents = vi.mocked(subscribeOrderEvents)
const StubView = defineComponent({ render: () => h('div') })

function emit(publicId: string, event: OrderEvent): void {
  const call = mockedSubscribeOrderEvents.mock.calls.find((args) =>
    String(args[0]).includes(publicId),
  )
  const handler = call?.[1]
  if (!handler) throw new Error(`assinatura não encontrada para ${publicId}`)
  handler(event)
}

async function mountComponent(path = '/cardapio') {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: StubView },
      { path: '/cardapio', name: 'menu', component: StubView },
      { path: '/pedido/:publicId', name: 'order', component: StubView },
    ],
  })
  await router.push(path)
  await router.isReady()
  const wrapper = mount(CustomerOrderNotifications, { global: { plugins: [router] } })
  await flushPromises()
  return { wrapper, router }
}

describe('CustomerOrderNotifications', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.useFakeTimers()
    mockedLoadOrderAccessToken.mockReturnValue('token-abc')
    mockedSubscribeOrderEvents.mockReturnValue(vi.fn())
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('notifica atualização de pedido aberto em outras telas do cliente', async () => {
    mockedFetchOrderHistory.mockResolvedValue({
      data: [
        {
          orderNumber: 1042,
          publicId: 'public-1',
          status: 'confirmed',
          fulfillment: 'delivery',
          items: [],
          subtotalCents: 0,
          deliveryFeeCents: 0,
          totalCents: 0,
          createdAt: '2026-11-27T10:00:00Z',
          updatedAt: '2026-11-27T10:00:00Z',
        },
      ],
      meta: { page: 1, pageSize: 20, total: 1, totalPages: 1 },
    })

    const { wrapper } = await mountComponent('/cardapio')
    expect(mockedSubscribeOrderEvents).toHaveBeenCalledWith(
      '/api/v1/orders/public-1/events',
      expect.any(Function),
    )

    emit('public-1', {
      type: 'order.updated',
      publicId: 'public-1',
      orderNumber: 99,
      status: 'ready',
      updatedAt: '2026-11-27T12:00:00Z',
    })
    await flushPromises()

    expect(wrapper.get('.status-toast').text()).toContain('Pedido #99: Pronto')
    expect(mockedPlayNotificationSound).toHaveBeenCalledTimes(1)
  })

  it('não duplica assinatura do pedido já aberto na tela de acompanhamento', async () => {
    mockedFetchOrderHistory.mockResolvedValue({
      data: [
        {
          orderNumber: 1042,
          publicId: 'public-1',
          status: 'confirmed',
          fulfillment: 'delivery',
          items: [],
          subtotalCents: 0,
          deliveryFeeCents: 0,
          totalCents: 0,
          createdAt: '2026-11-27T10:00:00Z',
          updatedAt: '2026-11-27T10:00:00Z',
        },
      ],
      meta: { page: 1, pageSize: 20, total: 1, totalPages: 1 },
    })

    await mountComponent('/pedido/public-1')

    expect(mockedSubscribeOrderEvents).not.toHaveBeenCalled()
  })

  it('encerra assinatura quando o pedido chega a status final', async () => {
    const stop = vi.fn()
    mockedSubscribeOrderEvents.mockReturnValue(stop)
    mockedFetchOrderHistory.mockResolvedValue({
      data: [
        {
          orderNumber: 1042,
          publicId: 'public-1',
          status: 'out_for_delivery',
          fulfillment: 'delivery',
          items: [],
          subtotalCents: 0,
          deliveryFeeCents: 0,
          totalCents: 0,
          createdAt: '2026-11-27T10:00:00Z',
          updatedAt: '2026-11-27T10:00:00Z',
        },
      ],
      meta: { page: 1, pageSize: 20, total: 1, totalPages: 1 },
    })

    await mountComponent('/cardapio')
    emit('public-1', {
      type: 'order.updated',
      publicId: 'public-1',
      orderNumber: 1042,
      status: 'delivered',
      updatedAt: '2026-11-27T12:30:00Z',
    })
    await flushPromises()

    expect(stop).toHaveBeenCalled()
  })

  it('inclui data e hora de realização na notificação quando o evento traz createdAt', async () => {
    mockedFetchOrderHistory.mockResolvedValue({
      data: [
        {
          orderNumber: 1042,
          publicId: 'public-1',
          status: 'confirmed',
          fulfillment: 'delivery',
          items: [],
          subtotalCents: 0,
          deliveryFeeCents: 0,
          totalCents: 0,
          createdAt: '2026-11-27T10:00:00Z',
          updatedAt: '2026-11-27T10:00:00Z',
        },
      ],
      meta: { page: 1, pageSize: 20, total: 1, totalPages: 1 },
    })

    const { wrapper } = await mountComponent('/cardapio')
    emit('public-1', {
      type: 'order.updated',
      publicId: 'public-1',
      orderNumber: 99,
      status: 'ready',
      createdAt: '2026-12-04T21:30:00Z',
      updatedAt: '2026-12-04T21:45:00Z',
    })
    await flushPromises()

    expect(wrapper.get('.status-toast').text()).toContain('realizado em 04/12/2026 às 18:30')
    expect(wrapper.get('.status-toast').text()).toContain('Pedido #99')
  })

  it('não faz nada quando não há token de histórico', async () => {
    mockedLoadOrderAccessToken.mockReturnValue(null)

    await mountComponent('/cardapio')

    expect(mockedFetchOrderHistory).not.toHaveBeenCalled()
    expect(mockedSubscribeOrderEvents).not.toHaveBeenCalled()
  })
})
