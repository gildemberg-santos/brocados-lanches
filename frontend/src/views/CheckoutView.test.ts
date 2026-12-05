import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { CHECKOUT_PREFERENCES_KEY, loadCheckoutPreferences } from '../features/checkout/preferences'
import { loadOrderAccessToken, saveOrderAccessToken } from '../features/orders/orderAccessToken'
import { fetchCustomerProfile } from '../services/customers'
import { fetchDeliveryZones } from '../services/deliveryZones'
import { ApiError } from '../services/http'
import { fetchMenu } from '../services/menu'
import { createOrder, fetchOrderQuote } from '../services/orders'
import { fetchStoreStatus } from '../services/store'
import { useCartStore } from '../stores/cart'
import {
  makeCatalogProduct,
  makeCategory,
  makeMenu,
  makeOption,
  makeOptionGroup,
} from '../test/fixtures/catalog'
import type { CustomerProfileLookupResponse } from '../types/order'
import type { PublicStoreStatus } from '../types/store'
import CheckoutView from './CheckoutView.vue'

vi.mock('../services/menu', () => ({ fetchMenu: vi.fn() }))
vi.mock('../services/deliveryZones', () => ({ fetchDeliveryZones: vi.fn() }))
vi.mock('../services/customers', () => ({ fetchCustomerProfile: vi.fn() }))
vi.mock('../services/orders', () => ({
  fetchOrderQuote: vi.fn(),
  createOrder: vi.fn(),
}))
vi.mock('../services/store', () => ({ fetchStoreStatus: vi.fn() }))

const mockedFetchMenu = vi.mocked(fetchMenu)
const mockedFetchDeliveryZones = vi.mocked(fetchDeliveryZones)
const mockedFetchCustomerProfile = vi.mocked(fetchCustomerProfile)
const mockedFetchOrderQuote = vi.mocked(fetchOrderQuote)
const mockedCreateOrder = vi.mocked(createOrder)
const mockedFetchStoreStatus = vi.mocked(fetchStoreStatus)

const StubView = defineComponent({ name: 'StubView', render: () => h('div') })
const product = makeCatalogProduct({
  id: 'product-1',
  optionGroups: [
    makeOptionGroup({ id: 'group-1', options: [makeOption({ id: 'option-1', name: 'Ao ponto' })] }),
  ],
})
const menu = makeMenu({ categories: [makeCategory({ products: [product] })] })
const quote = {
  subtotalCents: 2300,
  deliveryFeeCents: 800,
  totalCents: 3100,
  currency: 'BRL',
  items: [],
  warnings: [],
}
const created = {
  orderNumber: 1042,
  publicId: 'public-123',
  status: 'pending',
  fulfillment: 'delivery' as const,
  subtotalCents: 2300,
  deliveryFeeCents: 800,
  totalCents: 3100,
  createdAt: '2026-11-22T22:00:00Z',
  whatsappUrl: 'https://wa.me/5585999999999?text=pedido',
  accessToken: 'c'.repeat(43),
}

const storeStatus: PublicStoreStatus = {
  name: 'Brocados Lanches',
  status: 'open',
  isOpenManual: true,
  timezone: 'America/Fortaleza',
  deliveryTime: '30-90 min',
  whatsapp: '+5585999999999',
  instagram: '',
  address: 'Rua das Flores, 100',
  openingHours: [],
  pix: {
    active: true,
    key: '123e4567-e89b-12d3-a456-426614174000',
    merchantName: 'Brocados Lanches',
    merchantCity: 'Aquiraz',
  },
  nextOpeningAt: null,
  updatedAt: '2026-11-27T12:00:00Z',
}

interface MountOptions {
  seed?: boolean
  quoteError?: boolean
  createError?: boolean
  lookupResponse?: CustomerProfileLookupResponse
  lookupError?: boolean
  storeStatus?: PublicStoreStatus
}

async function mountCheckout(options: MountOptions = {}) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const cart = useCartStore()
  if (options.seed) {
    cart.add(product, { 'group-1': ['option-1'] }, [], '', 1)
  }

  mockedFetchMenu.mockResolvedValue(menu)
  mockedFetchStoreStatus.mockResolvedValue(options.storeStatus ?? storeStatus)
  mockedFetchDeliveryZones.mockResolvedValue([
    { id: 'zona-1', name: 'Centro', feeCents: 800, sortOrder: 1 },
  ])
  if (options.quoteError) {
    mockedFetchOrderQuote.mockRejectedValue(new Error('falha'))
  } else {
    mockedFetchOrderQuote.mockResolvedValue(quote)
  }
  if (options.createError) {
    mockedCreateOrder.mockRejectedValue(new Error('falha'))
  } else {
    mockedCreateOrder.mockResolvedValue(created)
  }
  if (options.lookupError) {
    mockedFetchCustomerProfile.mockRejectedValue(new Error('falha'))
  } else {
    mockedFetchCustomerProfile.mockResolvedValue(options.lookupResponse ?? { found: false })
  }

  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/cardapio', name: 'menu', component: StubView },
      { path: '/carrinho', name: 'cart', component: StubView },
      { path: '/checkout', name: 'checkout', component: StubView },
      { path: '/privacidade', name: 'privacy', component: StubView },
      { path: '/pedido/:publicId', name: 'order', component: StubView },
    ],
  })
  await router.push('/checkout')
  await router.isReady()

  const wrapper = mount(CheckoutView, { global: { plugins: [pinia, router] } })
  await flushPromises()

  return { wrapper, cart, router }
}

type CheckoutWrapper = Awaited<ReturnType<typeof mountCheckout>>['wrapper']

async function chooseDeliveryZone(wrapper: CheckoutWrapper): Promise<void> {
  await wrapper.get('select[name="zoneId"]').setValue('zona-1')
  await flushPromises()
  vi.advanceTimersByTime(300)
  await flushPromises()
}

async function advanceCustomerLookup(): Promise<void> {
  vi.advanceTimersByTime(600)
  await flushPromises()
}

function seedPreferences(preferences: Record<string, unknown>): void {
  localStorage.setItem(CHECKOUT_PREFERENCES_KEY, JSON.stringify({ version: 1, preferences }))
}

async function fillForm(wrapper: CheckoutWrapper): Promise<void> {
  await wrapper.get('select[name="zoneId"]').setValue('zona-1')
  await wrapper.get('input[name="customerName"]').setValue('Maria Silva')
  await wrapper.get('input[name="phone"]').setValue('85999999999')
  await wrapper.get('input[name="street"]').setValue('Rua das Flores')
  await wrapper.get('input[name="number"]').setValue('450')
  await wrapper.get('input[name="district"]').setValue('Tapera')
  await wrapper.get('input[name="zipCode"]').setValue('61700000')
  if (wrapper.find('input[name="changeFor"]').exists()) {
    await wrapper.get('input[name="changeFor"]').setValue('50,00')
  }
  await wrapper.get('textarea[name="note"]').setValue('Sem cebola')
  await flushPromises()
  vi.advanceTimersByTime(300)
  await flushPromises()
}

describe('CheckoutView', () => {
  beforeEach(() => {
    localStorage.clear()
    sessionStorage.clear()
    vi.clearAllMocks()
    vi.useFakeTimers()
  })

  afterEach(() => {
    vi.useRealTimers()
  })

  it('shows the empty state when the cart has no items', async () => {
    const { wrapper } = await mountCheckout()

    expect(wrapper.text()).toContain('Seu carrinho está vazio')
    expect(mockedFetchOrderQuote).not.toHaveBeenCalled()
  })

  it('não cota o pedido após recarregar sem zona de entrega', async () => {
    const { wrapper } = await mountCheckout({ seed: true })

    expect(mockedFetchOrderQuote).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Escolha uma zona de entrega para calcular o total.')
    expect(wrapper.text()).not.toContain('Não foi possível')
  })

  it('não mostra BR Code no checkout: a cobrança vem após o pedido gravado', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await chooseDeliveryZone(wrapper)
    await wrapper.get('input[name="paymentMethod"][value="pix"]').setValue(true)
    await flushPromises()

    expect(wrapper.find('[data-testid="pix-payment-panel"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="pix-brcode"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('o pedido é gravado no servidor primeiro')
    expect(wrapper.text()).toContain('QR Code aparece na confirmação')
  })

  it('ignora cotação antiga quando a entrega muda durante o cálculo', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    let resolveFirst: (value: typeof quote) => void = () => {}
    const firstQuote = new Promise<typeof quote>((resolve) => {
      resolveFirst = resolve
    })
    const secondQuote = { ...quote, deliveryFeeCents: 0, totalCents: 2300 }
    mockedFetchOrderQuote.mockReturnValueOnce(firstQuote).mockResolvedValue(secondQuote)

    await chooseDeliveryZone(wrapper)
    expect(mockedFetchOrderQuote).toHaveBeenCalledTimes(1)

    await wrapper.get('input[name="fulfillment"][value="pickup"]').setValue(true)
    vi.advanceTimersByTime(300)
    await flushPromises()
    expect(mockedFetchOrderQuote).toHaveBeenCalledTimes(2)

    resolveFirst(quote)
    await flushPromises()

    const review = wrapper.get('[data-testid="review-total"]')
    expect(review.text()).toContain('23,00')
    expect(review.text()).not.toContain('31,00')
  })

  it('recota quando o servidor recusa o total antigo', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)

    const outdated = new ApiError(409, 'CONFLICT', 'O total do pedido mudou.', [
      { field: 'expectedTotalCents', code: 'OUTDATED' },
    ])
    mockedCreateOrder.mockRejectedValueOnce(outdated)
    mockedFetchOrderQuote.mockResolvedValueOnce({ ...quote, totalCents: 4100 })

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).toHaveBeenCalledTimes(1)
    expect(mockedFetchOrderQuote).toHaveBeenCalledTimes(2)
    expect(wrapper.get('[data-testid="review-total"]').text()).toContain('41,00')
    expect(wrapper.text()).toContain(
      'O total foi atualizado. Envie o pedido novamente para confirmar.',
    )
    expect(wrapper.text()).not.toContain('código Pix')
  })

  it('avisa sobre total alterado com qualquer forma de pagamento', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)
    mockedCreateOrder.mockRejectedValueOnce(
      new ApiError(409, 'CONFLICT', 'O total do pedido mudou.', [
        { field: 'expectedTotalCents', code: 'OUTDATED' },
      ]),
    )

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain(
      'O total foi atualizado. Envie o pedido novamente para confirmar.',
    )
    expect(wrapper.text()).not.toContain('código Pix')
  })

  it('avisa falha na recotação em vez de dizer que o total mudou', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)
    mockedCreateOrder.mockRejectedValueOnce(
      new ApiError(409, 'CONFLICT', 'O total do pedido mudou.', [
        { field: 'expectedTotalCents', code: 'OUTDATED' },
      ]),
    )
    mockedFetchOrderQuote.mockRejectedValueOnce(new Error('falha'))

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('Não foi possível atualizar o total')
    expect(wrapper.text()).not.toContain('O total mudou')
  })

  it('revalida o troco com o novo total após conflito de cotação', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)
    mockedCreateOrder.mockRejectedValueOnce(
      new ApiError(409, 'CONFLICT', 'O total do pedido mudou.', [
        { field: 'expectedTotalCents', code: 'OUTDATED' },
      ]),
    )
    mockedFetchOrderQuote.mockResolvedValueOnce({ ...quote, totalCents: 6100 })

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).toHaveBeenCalledTimes(1)
    expect(wrapper.text()).toContain('Informe um valor maior ou igual ao total do pedido.')
    expect(wrapper.text()).toContain('Revise os dados do pedido')
  })

  it('exibe mensagem específica quando o servidor recusa Pix desativado', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)
    await wrapper.get('input[name="paymentMethod"][value="pix"]').setValue(true)
    await flushPromises()
    mockedCreateOrder.mockRejectedValueOnce(
      new ApiError(422, 'VALIDATION_ERROR', 'pix is currently unavailable', [
        { field: 'payment.method', code: 'INVALID' },
      ]),
    )

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('Pix não está disponível no momento')
  })

  it('limpa o estado de cotação quando o carrinho esvazia durante o cálculo', async () => {
    const { wrapper, cart } = await mountCheckout({ seed: true })
    let resolveQuote: (value: typeof quote) => void = () => {}
    mockedFetchOrderQuote.mockReturnValueOnce(
      new Promise<typeof quote>((resolve) => {
        resolveQuote = resolve
      }),
    )

    await chooseDeliveryZone(wrapper)
    expect(wrapper.text()).toContain('Calculando o total no servidor…')

    cart.clear()
    await flushPromises()
    expect((wrapper.vm as unknown as { quoteLoading: boolean }).quoteLoading).toBe(false)
    expect(wrapper.text()).not.toContain('Calculando o total no servidor…')
    expect(wrapper.text()).toContain('Seu carrinho está vazio')
    resolveQuote(quote)
    await flushPromises()
  })

  it('não envia o pedido se o checkout mudar durante a recotação do envio', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)
    await wrapper.get('input[name="paymentMethod"][value="pix"]').setValue(true)
    await flushPromises()

    let resolveQuote: (value: typeof quote) => void = () => {}
    const delayedQuote = new Promise<typeof quote>((resolve) => {
      resolveQuote = resolve
    })
    mockedFetchOrderQuote.mockReturnValueOnce(delayedQuote)

    const vm = wrapper.vm as unknown as { quotedRequest: string }
    vm.quotedRequest = 'desatualizado'

    const submission = wrapper.get('form').trigger('submit')
    await flushPromises()
    expect(mockedFetchOrderQuote).toHaveBeenCalledTimes(3)

    await wrapper.get('input[name="fulfillment"][value="pickup"]').setValue(true)
    resolveQuote(quote)
    await submission
    await flushPromises()

    expect(mockedCreateOrder).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('O carrinho mudou. Revise o pedido e tente novamente.')
  })

  it('impede o envio com Pix quando a integração está desativada', async () => {
    const { wrapper } = await mountCheckout({
      seed: true,
      storeStatus: { ...storeStatus, pix: { ...storeStatus.pix, active: false } },
    })
    await chooseDeliveryZone(wrapper)
    await wrapper.get('input[name="paymentMethod"][value="pix"]').setValue(true)
    await flushPromises()

    expect(wrapper.find('[data-testid="pix-payment-panel"]').exists()).toBe(false)
    expect(wrapper.text()).toContain('Pix indisponível no momento')
    expect((wrapper.get('button[type="submit"]').element as HTMLButtonElement).disabled).toBe(true)
  })

  it('não envia o pedido com Pix quando a integração está desativada', async () => {
    const { wrapper } = await mountCheckout({
      seed: true,
      storeStatus: { ...storeStatus, pix: { ...storeStatus.pix, active: false } },
    })
    await wrapper.get('input[name="paymentMethod"][value="pix"]').setValue(true)
    await fillForm(wrapper)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Pix indisponível no momento')
  })

  it('preenche o checkout com as preferências salvas no próximo pedido', async () => {
    seedPreferences({
      fulfillment: 'pickup',
      zoneId: 'zona-antiga',
      customerName: 'João Souza',
      phone: '85988888888',
      paymentMethod: 'pix',
    })

    const { wrapper } = await mountCheckout({ seed: true })

    expect(
      (wrapper.get('input[name="fulfillment"][value="pickup"]').element as HTMLInputElement)
        .checked,
    ).toBe(true)
    expect((wrapper.get('input[name="customerName"]').element as HTMLInputElement).value).toBe(
      'João Souza',
    )
    expect((wrapper.get('input[name="phone"]').element as HTMLInputElement).value).toBe(
      '85988888888',
    )
    expect(
      (wrapper.get('input[name="paymentMethod"][value="pix"]').element as HTMLInputElement).checked,
    ).toBe(true)
    // A troca de forma de pagamento restaurada dispara recotação para aplicar/remover taxa de cartão.
    expect(mockedFetchOrderQuote).toHaveBeenCalledTimes(2)
  })

  it('descarta uma zona salva que não está mais ativa', async () => {
    seedPreferences({ fulfillment: 'delivery', zoneId: 'zona-inexistente' })

    const { wrapper } = await mountCheckout({ seed: true })

    expect((wrapper.get('select[name="zoneId"]').element as HTMLSelectElement).value).toBe('')
    expect(mockedFetchOrderQuote).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Escolha uma zona de entrega para calcular o total.')
  })

  it('não reapresenta zona inativa salva na retirada ao voltar para entrega', async () => {
    seedPreferences({ fulfillment: 'pickup', zoneId: 'zona-inexistente' })

    const { wrapper } = await mountCheckout({ seed: true })
    mockedFetchOrderQuote.mockClear()
    await wrapper.get('input[name="fulfillment"][value="delivery"]').setValue(true)
    await flushPromises()

    expect((wrapper.get('select[name="zoneId"]').element as HTMLSelectElement).value).toBe('')
    expect(mockedFetchOrderQuote).not.toHaveBeenCalled()
  })

  it('preenche os dados associados quando o telefone identifica o cliente salvo', async () => {
    seedPreferences({
      fulfillment: 'delivery',
      zoneId: 'zona-1',
      customerName: 'João Souza',
      phone: '85988888888',
      street: 'Rua Salva',
      number: '10',
      complement: '',
      district: 'Centro',
      city: 'Aquiraz',
      state: 'CE',
      zipCode: '61700000',
      paymentMethod: 'pix',
    })

    const { wrapper } = await mountCheckout({ seed: true })

    await wrapper.get('input[name="customerName"]').setValue('Outro Nome')
    await wrapper.get('input[name="phone"]').setValue('85999999999')
    await wrapper.get('select[name="zoneId"]').setValue('')
    await wrapper.get('input[name="street"]').setValue('')
    await flushPromises()

    await wrapper.get('input[name="phone"]').setValue('85988888888')
    await flushPromises()

    expect((wrapper.get('input[name="customerName"]').element as HTMLInputElement).value).toBe(
      'Outro Nome',
    )
    expect((wrapper.get('select[name="zoneId"]').element as HTMLSelectElement).value).toBe('zona-1')
    expect((wrapper.get('input[name="street"]').element as HTMLInputElement).value).toBe(
      'Rua Salva',
    )
    expect(
      (wrapper.get('input[name="paymentMethod"][value="pix"]').element as HTMLInputElement).checked,
    ).toBe(true)
    expect(mockedFetchCustomerProfile).not.toHaveBeenCalled()
  })

  it('busca o perfil no servidor quando o telefone identifica o cliente', async () => {
    const { wrapper } = await mountCheckout({
      seed: true,
      lookupResponse: {
        found: true,
        profile: {
          name: 'Maria Silva',
          phone: '(85) 99999-9999',
          fulfillment: 'delivery',
          zone: { id: 'zona-1', name: 'Centro' },
          address: {
            street: 'Rua das Flores',
            number: '450',
            complement: 'Apto 2',
            district: 'Tapera',
            city: 'Aquiraz',
            state: 'CE',
            zipCode: '61700000',
          },
          paymentMethod: 'pix',
        },
      },
    })

    await wrapper.get('input[name="phone"]').setValue('85977777777')
    await advanceCustomerLookup()

    expect(mockedFetchCustomerProfile).toHaveBeenCalledWith('(85) 97777-7777')
    expect((wrapper.get('input[name="customerName"]').element as HTMLInputElement).value).toBe(
      'Maria Silva',
    )
    expect((wrapper.get('select[name="zoneId"]').element as HTMLSelectElement).value).toBe('zona-1')
    expect((wrapper.get('input[name="street"]').element as HTMLInputElement).value).toBe(
      'Rua das Flores',
    )
    expect(
      (wrapper.get('input[name="paymentMethod"][value="pix"]').element as HTMLInputElement).checked,
    ).toBe(true)
    expect(wrapper.text()).toContain('Dados encontrados. Confira e ajuste se necessário.')
  })

  it('mantém o DDD ao colar o telefone com prefixo +55 antes da busca', async () => {
    const { wrapper } = await mountCheckout({
      seed: true,
      lookupResponse: { found: true, profile: { name: 'Maria Silva' } },
    })

    await wrapper.get('input[name="phone"]').setValue('+5585999999999')
    await advanceCustomerLookup()

    expect((wrapper.get('input[name="phone"]').element as HTMLInputElement).value).toBe(
      '(85) 99999-9999',
    )
    expect(mockedFetchCustomerProfile).toHaveBeenCalledWith('(85) 99999-9999')
    expect((wrapper.get('input[name="customerName"]').element as HTMLInputElement).value).toBe(
      'Maria Silva',
    )
  })

  it('não sobrescreve nome, observação ou troco ao aplicar o perfil buscado', async () => {
    const { wrapper } = await mountCheckout({
      seed: true,
      lookupResponse: {
        found: true,
        profile: {
          name: 'Maria Silva',
          zone: { id: 'zona-antiga', name: 'Antiga' },
        },
      },
    })

    await wrapper.get('input[name="customerName"]').setValue('Outro Nome')
    await wrapper.get('textarea[name="note"]').setValue('Sem cebola')
    await wrapper.get('input[name="changeFor"]').setValue('50,00')
    await wrapper.get('input[name="phone"]').setValue('85977777777')
    await advanceCustomerLookup()

    expect((wrapper.get('input[name="customerName"]').element as HTMLInputElement).value).toBe(
      'Outro Nome',
    )
    expect((wrapper.get('textarea[name="note"]').element as HTMLInputElement).value).toBe(
      'Sem cebola',
    )
    expect((wrapper.get('input[name="changeFor"]').element as HTMLInputElement).value).toBe('50,00')
    expect((wrapper.get('select[name="zoneId"]').element as HTMLSelectElement).value).toBe('')
  })

  it('não consulta o servidor sem telefone completo ou com opt-out', async () => {
    const { wrapper } = await mountCheckout({ seed: true })

    await wrapper.get('input[name="phone"]').setValue('85977')
    await advanceCustomerLookup()
    expect(mockedFetchCustomerProfile).not.toHaveBeenCalled()

    await wrapper.get('input[name="saveCustomerProfile"]').setValue(false)
    await wrapper.get('input[name="phone"]').setValue('85977777777')
    await advanceCustomerLookup()
    expect(mockedFetchCustomerProfile).not.toHaveBeenCalled()
  })

  it('mostra erro amigável se a busca falhar', async () => {
    const { wrapper } = await mountCheckout({ seed: true, lookupError: true })

    await wrapper.get('input[name="phone"]').setValue('85977777777')
    await advanceCustomerLookup()

    expect(wrapper.text()).toContain('Não foi possível buscar seus dados agora.')
    expect(wrapper.text()).not.toContain('falha')
  })

  it('ignora a resposta antiga quando o telefone muda durante a busca', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    let resolveFirst: (value: CustomerProfileLookupResponse) => void = () => {}
    const firstLookup = new Promise<CustomerProfileLookupResponse>((resolve) => {
      resolveFirst = resolve
    })
    mockedFetchCustomerProfile
      .mockReturnValueOnce(firstLookup)
      .mockResolvedValue({ found: true, profile: { name: 'Segundo Cliente' } })

    await wrapper.get('input[name="phone"]').setValue('85977777777')
    vi.advanceTimersByTime(600)
    await flushPromises()
    expect(mockedFetchCustomerProfile).toHaveBeenCalledTimes(1)

    await wrapper.get('input[name="phone"]').setValue('85988888888')
    await advanceCustomerLookup()
    expect(mockedFetchCustomerProfile).toHaveBeenCalledTimes(2)

    resolveFirst({ found: true, profile: { name: 'Primeiro Cliente' } })
    await flushPromises()

    expect((wrapper.get('input[name="customerName"]').element as HTMLInputElement).value).toBe(
      'Segundo Cliente',
    )
  })

  it('avisa que as escolhas podem ser buscadas e oferece opt-out', async () => {
    const { wrapper } = await mountCheckout({ seed: true })

    expect(wrapper.text()).toContain('podemos buscar e salvar suas escolhas')
    expect(wrapper.text()).toContain('Buscar e salvar meus dados para agilizar meus pedidos')
    expect(wrapper.find('a[href="/privacidade"]').exists()).toBe(true)
    expect(
      (wrapper.get('input[name="saveCustomerProfile"]').element as HTMLInputElement).checked,
    ).toBe(true)
  })

  it('shows server totals and catalog item names', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await chooseDeliveryZone(wrapper)

    expect(wrapper.text()).toContain('23,00')
    expect(wrapper.text()).toContain('8,00')
    expect(wrapper.text()).toContain('31,00')
    expect(wrapper.text()).toContain('Brocado Cheddar')
    expect(mockedFetchOrderQuote).toHaveBeenCalledTimes(1)
  })

  it('shows a quote error with retry', async () => {
    const { wrapper } = await mountCheckout({ seed: true, quoteError: true })
    await chooseDeliveryZone(wrapper)
    const review = wrapper.get('section[aria-labelledby="review-title"]')

    expect(wrapper.text()).toContain('Não foi possível')
    expect(wrapper.text()).toContain('Tentar novamente')
    expect(review.text()).toContain('Aguardando cotação')
    expect(review.get('button[type="submit"]').attributes('disabled')).toBeDefined()
  })

  it('mantém a revisão e o envio como última etapa com o total cotado', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await chooseDeliveryZone(wrapper)
    const review = wrapper.get('section[aria-labelledby="review-title"]')

    expect(wrapper.get('#review-title').text()).toContain('5. Revisão e envio')
    expect(review.get('[data-testid="review-total"]').text()).toContain('31,00')
    expect(review.text()).toContain('Enviar pedido')
    expect(review.find('button[type="submit"]').exists()).toBe(true)

    await wrapper.get('input[name="fulfillment"][value="pickup"]').setValue(true)
    await flushPromises()
    vi.advanceTimersByTime(300)
    await flushPromises()

    expect(wrapper.get('#review-title').text()).toContain('4. Revisão e envio')
    expect(wrapper.find('section[aria-labelledby="address-title"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="review-total"]').text()).toContain('31,00')
  })

  it('validates the form before submitting', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.text()).toContain('Informe seu nome completo.')
    expect(mockedCreateOrder).not.toHaveBeenCalled()
  })

  it('associa as seções aos títulos existentes', async () => {
    const { wrapper } = await mountCheckout({ seed: true })

    const sections = wrapper.findAll('section[aria-labelledby]')
    expect(sections.length).toBeGreaterThan(0)
    for (const section of sections) {
      const titleId = section.attributes('aria-labelledby')
      expect(titleId).toBeTruthy()
      expect(wrapper.find(`#${titleId}`).exists()).toBe(true)
    }
    expect(wrapper.find('#customer-title').exists()).toBe(true)
    expect(wrapper.find('#payment-title').exists()).toBe(true)
  })

  it('coloca a identificação do cliente antes das demais etapas', async () => {
    const { wrapper } = await mountCheckout({ seed: true })

    const titles = wrapper.findAll('section[aria-labelledby] h2').map((title) => title.text())
    expect(titles).toEqual([
      '1. Seus dados',
      '2. Recebimento',
      '3. Entrega',
      '4. Pagamento',
      '5. Revisão e envio',
    ])
    expect(wrapper.text()).toContain(
      'Informe o telefone para preencher as escolhas salvas neste navegador ou no servidor.',
    )
  })

  it('associa cada erro de campo ao input correspondente', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    await wrapper.get('input[name="city"]').setValue('')
    await wrapper.get('input[name="state"]').setValue('')
    await wrapper.get('textarea[name="note"]').setValue('x'.repeat(281))
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(wrapper.get('[name="zoneId"]').attributes('aria-invalid')).toBe('true')
    expect(wrapper.get('#checkout-zoneId-error').text()).not.toBe('')

    await chooseDeliveryZone(wrapper)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    const fields: ReadonlyArray<readonly [name: string, id: string]> = [
      ['street', 'checkout-street'],
      ['number', 'checkout-number'],
      ['district', 'checkout-district'],
      ['zipCode', 'checkout-zipCode'],
      ['city', 'checkout-city'],
      ['state', 'checkout-state'],
      ['customerName', 'checkout-customerName'],
      ['phone', 'checkout-phone'],
      ['changeFor', 'checkout-changeFor'],
      ['note', 'checkout-note'],
    ]

    for (const [name, id] of fields) {
      const input = wrapper.get(`[name="${name}"]`)
      const error = wrapper.get(`#${id}-error`)

      expect(input.attributes('id')).toBe(id)
      expect(input.attributes('aria-describedby')).toBe(`${id}-error`)
      expect(input.attributes('aria-invalid')).toBe('true')
      expect(error.text()).not.toBe('')
    }

    for (const error of wrapper.findAll('small.field-error')) {
      const errorId = error.attributes('id')
      expect(errorId).toBeTruthy()
      expect(wrapper.get(`[aria-describedby="${errorId}"]`).attributes('aria-invalid')).toBe('true')
    }
  })

  it('clears the cart and navigates after the order is created', async () => {
    const { wrapper, cart, router } = await mountCheckout({ seed: true })
    await fillForm(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).toHaveBeenCalledTimes(1)
    const [request, key] = mockedCreateOrder.mock.calls[0]
    expect(request.payment.changeForCents).toBe(5000)
    expect(request.saveCustomerProfile).toBe(true)
    expect(request).not.toHaveProperty('paymentMethod')
    expect(request.payment.method).toBe('cash')
    expect(key.length).toBeGreaterThanOrEqual(16)
    expect(cart.isEmpty).toBe(true)
    expect(router.currentRoute.value.name).toBe('order')
    expect(sessionStorage.getItem('brocados:handoff:public-123')).toContain('wa.me')

    const preferences = loadCheckoutPreferences()
    expect(preferences).toMatchObject({
      fulfillment: 'delivery',
      zoneId: 'zona-1',
      customerName: 'Maria Silva',
      phone: '(85) 99999-9999',
      street: 'Rua das Flores',
      number: '450',
      district: 'Tapera',
      city: 'Aquiraz',
      state: 'CE',
      zipCode: '61700000',
      paymentMethod: 'cash',
    })
    const stored = localStorage.getItem(CHECKOUT_PREFERENCES_KEY) ?? ''
    expect(stored).not.toContain('Sem cebola')
    expect(stored).not.toContain('50,00')
    expect(loadOrderAccessToken()).toBe(created.accessToken)
  })

  it('reenvia o token salvo ao criar outro pedido', async () => {
    const accessToken = 'a'.repeat(43)
    saveOrderAccessToken(accessToken)
    const { wrapper } = await mountCheckout({ seed: true })
    await fillForm(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder.mock.calls[0][2]).toBe(accessToken)
  })

  it('envia opt-out e apaga as preferências quando o cliente desmarca a opção', async () => {
    seedPreferences({
      fulfillment: 'delivery',
      zoneId: 'zona-1',
      customerName: 'João Souza',
      phone: '85988888888',
      city: 'Aquiraz',
      state: 'CE',
    })
    const { wrapper } = await mountCheckout({ seed: true })
    expect(loadCheckoutPreferences()).not.toBeNull()

    await wrapper.get('input[name="saveCustomerProfile"]').setValue(false)
    expect(loadCheckoutPreferences()).toBeNull()

    await fillForm(wrapper)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder.mock.calls[0][0].saveCustomerProfile).toBe(false)
    expect(localStorage.getItem(CHECKOUT_PREFERENCES_KEY)).toBeNull()
  })

  it('keeps the cart when the order fails', async () => {
    const { wrapper, cart } = await mountCheckout({ seed: true, createError: true })
    await fillForm(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(cart.isEmpty).toBe(false)
    expect(wrapper.text()).toContain('Não foi possível enviar o pedido')
    expect(loadCheckoutPreferences()).toBeNull()
  })

  it('reuses the idempotency key when retrying the same request', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    mockedCreateOrder.mockRejectedValueOnce(new Error('falha de rede'))
    await fillForm(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).toHaveBeenCalledTimes(2)
    expect(mockedCreateOrder.mock.calls[0][1]).toBe(mockedCreateOrder.mock.calls[1][1])
  })

  it('renews the idempotency key when the request changes after an error', async () => {
    const { wrapper } = await mountCheckout({ seed: true })
    mockedCreateOrder.mockRejectedValueOnce(new Error('falha de rede'))
    await fillForm(wrapper)

    await wrapper.get('form').trigger('submit')
    await flushPromises()
    await wrapper.get('input[name="phone"]').setValue('85988888888')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(mockedCreateOrder).toHaveBeenCalledTimes(2)
    expect(mockedCreateOrder.mock.calls[0][1]).not.toBe(mockedCreateOrder.mock.calls[1][1])
  })
})
