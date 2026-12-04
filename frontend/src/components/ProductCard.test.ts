import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it } from 'vitest'

import { useCartStore } from '../stores/cart'
import { makeCatalogProduct, makeProduct } from '../test/fixtures/catalog'
import ProductCard from './ProductCard.vue'

const StubView = defineComponent({
  name: 'StubView',
  render: () => h('div'),
})

async function mountCard(product = makeProduct()) {
  const pinia = createPinia()
  setActivePinia(pinia)
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'home', component: StubView },
      { path: '/produto/:slug', name: 'product', component: StubView },
    ],
  })

  await router.push('/')
  await router.isReady()

  const wrapper = mount(ProductCard, {
    props: { product },
    global: {
      plugins: [pinia, router],
    },
  })

  return { wrapper, pinia, router }
}

describe('ProductCard', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('links to the product detail with name, description and price', async () => {
    const { wrapper } = await mountCard()

    const link = wrapper.get('a')
    expect(link.attributes('href')).toBe('/produto/brocado-cheddar')
    expect(link.attributes('aria-label')).toBe('Ver detalhes de Brocado Cheddar')
    expect(wrapper.text()).toContain('Brocado Cheddar')
    expect(wrapper.text()).toContain('Blend artesanal com cheddar.')
    expect(wrapper.text()).toContain('23,00')
    expect(wrapper.text()).toContain('Ver item')
  })

  it('marks a sold-out product without an enabled add action', async () => {
    const { wrapper } = await mountCard(makeProduct({ available: false }))

    expect(wrapper.text()).toContain('Esgotado')
    expect(wrapper.text()).toContain('Indisponível')
    expect(wrapper.get('a').attributes('aria-label')).toBe(
      'Ver detalhes de Brocado Cheddar (esgotado)',
    )
  })

  it('uses the product name as image alt when no alt was provided', async () => {
    const { wrapper } = await mountCard()

    expect(wrapper.get('[role="img"]').attributes('aria-label')).toBe('Brocado Cheddar')
  })

  it('shows quantity control when the product is already in the cart', async () => {
    const product = makeProduct({ id: 'product-1' })
    const { wrapper, pinia } = await mountCard(product)
    const cart = useCartStore(pinia)
    cart.add(makeCatalogProduct({ id: 'product-1' }), {}, [], '', 2)
    await wrapper.vm.$nextTick()

    expect(wrapper.get('.product-quantity-control__value').text()).toBe('2')
    expect(wrapper.get('a').attributes('aria-label')).toBe(
      'Ver detalhes de Brocado Cheddar (2 itens no carrinho)',
    )
    expect(wrapper.classes()).toContain('product-card--in-cart')
  })

  it('increases and decreases quantity from the catalog card for quick-add products', async () => {
    const product = makeProduct({ id: 'product-1' })
    const { wrapper, pinia } = await mountCard(product)
    const cart = useCartStore(pinia)
    cart.add(makeCatalogProduct({ id: 'product-1' }), {}, [], '', 1)
    await wrapper.vm.$nextTick()

    await wrapper.get('[aria-label="Aumentar Brocado Cheddar no carrinho"]').trigger('click')
    await wrapper.vm.$nextTick()
    expect(cart.count).toBe(2)

    await wrapper.get('[aria-label="Diminuir Brocado Cheddar no carrinho"]').trigger('click')
    await wrapper.vm.$nextTick()
    expect(cart.count).toBe(1)
  })

  it('navigates to detail when increasing a product that requires customization', async () => {
    const product = makeProduct({
      id: 'product-1',
      optionGroups: [
        {
          id: 'g1',
          name: 'Tamanho',
          required: true,
          minSelections: 1,
          maxSelections: 1,
          options: [{ id: 'o1', name: 'P', priceCents: 0, available: true }],
        },
      ],
    })
    const { wrapper, pinia, router } = await mountCard(product)
    const cart = useCartStore(pinia)
    cart.items.push({
      key: 'custom-line',
      productId: 'product-1',
      optionIds: ['o1'],
      addonIds: [],
      quantity: 1,
      note: '',
    })
    await wrapper.vm.$nextTick()

    await wrapper.get('[aria-label="Personalizar Brocado Cheddar"]').trigger('click')
    await wrapper.vm.$nextTick()
    await new Promise((resolve) => setTimeout(resolve, 0))

    expect(router.currentRoute.value.name).toBe('product')
    expect(cart.count).toBe(1)
  })
})
