import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { describe, expect, it, vi, beforeEach } from 'vitest'

import { fetchAdminOrderSummary } from '../../services/adminOrders'
import { todayInStoreTimezone } from '../../features/admin-orders/dates'
import { useAdminRealtimeStore } from '../../stores/adminRealtime'
import AdminCashierView from './AdminCashierView.vue'

vi.mock('../../services/adminOrders', () => ({
  fetchAdminOrderSummary: vi.fn(),
}))

const mockedSummary = vi.mocked(fetchAdminOrderSummary)

describe('AdminCashierView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    setActivePinia(createPinia())
  })

  it('mostra totais e quebras por status e pagamento', async () => {
    mockedSummary.mockResolvedValue({
      orderCount: 3,
      subtotalCents: 8000,
      deliveryFeeCents: 1500,
      cardFeeCents: 200,
      totalCents: 9700,
      byStatus: [
        { status: 'delivered', count: 2, totalCents: 7000 },
        { status: 'pending', count: 1, totalCents: 2700 },
      ],
      byPaymentMethod: [
        { method: 'pix', count: 2, totalCents: 7000 },
        { method: 'cash', count: 1, totalCents: 2700 },
      ],
    })

    const wrapper = mount(AdminCashierView)
    await flushPromises()

    expect(wrapper.text()).toContain('Caixa')
    expect(wrapper.text()).toContain('97,00')
    expect(wrapper.text()).toContain('Pedidos')
    expect(wrapper.text()).toContain('Subtotal dos itens')
    expect(wrapper.text()).toContain('80,00')
    expect(wrapper.text()).toContain('Taxas de entrega')
    expect(wrapper.text()).toContain('15,00')
    expect(wrapper.text()).toContain('Taxas de cartão')
    expect(wrapper.text()).toContain('2,00')
    expect(wrapper.text()).toContain('Entregue')
    expect(wrapper.text()).toContain('Pix')
    expect(wrapper.text()).toContain('Dinheiro')
  })

  it('abre o caixa no dia de hoje por padrão', async () => {
    mockedSummary.mockResolvedValue({
      orderCount: 0,
      subtotalCents: 0,
      deliveryFeeCents: 0,
      cardFeeCents: 0,
      totalCents: 0,
      byStatus: [],
      byPaymentMethod: [],
    })

    mount(AdminCashierView)
    await flushPromises()

    const today = todayInStoreTimezone()
    expect(mockedSummary).toHaveBeenCalledWith({ from: today, to: today })
  })

  it('aplica filtros ao resumo', async () => {
    mockedSummary.mockResolvedValue({
      orderCount: 0,
      subtotalCents: 0,
      deliveryFeeCents: 0,
      cardFeeCents: 0,
      totalCents: 0,
      byStatus: [],
      byPaymentMethod: [],
    })

    const wrapper = mount(AdminCashierView)
    await flushPromises()

    await wrapper.find('#order-status').setValue('delivered')
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(mockedSummary).toHaveBeenLastCalledWith(expect.objectContaining({ status: 'delivered' }))
  })

  it('atualiza o resumo quando chega evento de pedido', async () => {
    mockedSummary
      .mockResolvedValueOnce({
        orderCount: 1,
        subtotalCents: 2000,
        deliveryFeeCents: 500,
        cardFeeCents: 0,
        totalCents: 2500,
        byStatus: [{ status: 'pending', count: 1, totalCents: 2500 }],
        byPaymentMethod: [{ method: 'cash', count: 1, totalCents: 2500 }],
      })
      .mockResolvedValueOnce({
        orderCount: 2,
        subtotalCents: 4500,
        deliveryFeeCents: 1000,
        cardFeeCents: 0,
        totalCents: 5500,
        byStatus: [{ status: 'pending', count: 2, totalCents: 5500 }],
        byPaymentMethod: [{ method: 'cash', count: 2, totalCents: 5500 }],
      })

    const wrapper = mount(AdminCashierView)
    await flushPromises()
    const realtime = useAdminRealtimeStore()

    realtime.lastEvent = {
      type: 'order.created',
      orderId: 'order-2',
      orderNumber: 1043,
      status: 'pending',
      createdAt: '2026-11-22T04:00:00Z',
      updatedAt: '2026-11-22T04:00:00Z',
    }
    await flushPromises()

    expect(mockedSummary).toHaveBeenCalledTimes(2)
    expect(wrapper.text()).toContain('55,00')
    expect(wrapper.text()).toContain('2')
  })

  it('mostra erro e permite tentar novamente', async () => {
    mockedSummary.mockRejectedValueOnce(new Error('boom')).mockResolvedValueOnce({
      orderCount: 0,
      subtotalCents: 0,
      deliveryFeeCents: 0,
      cardFeeCents: 0,
      totalCents: 0,
      byStatus: [],
      byPaymentMethod: [],
    })

    const wrapper = mount(AdminCashierView)
    await flushPromises()

    expect(wrapper.text()).toContain('Não foi possível entrar')
    await wrapper.get('[role="alert"] button').trigger('click')
    await flushPromises()
    expect(mockedSummary).toHaveBeenCalledTimes(2)
  })
})
