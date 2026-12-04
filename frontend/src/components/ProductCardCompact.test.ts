import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent, h } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { beforeEach, describe, expect, it } from 'vitest'

import { useCartStore } from '../stores/cart'
import { makeCatalogProduct, makeProduct } from '../test/fixtures/catalog'
import ProductCardCompact from './ProductCardCompact.vue'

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

  const wrapper = mount(ProductCardCompact, {
    props: { product },
    global: {
      plugins: [pinia, router],
    },
  })

  return { wrapper, pinia }
}

describe('ProductCardCompact', () => {
  beforeEach(() => {
    localStorage.clear()
  })

  it('shows the compact product summary and links to the detail', async () => {
    const { wrapper } = await mountCard()

    expect(wrapper.get('a').attributes('href')).toBe('/produto/brocado-cheddar')
    expect(wrapper.text()).toContain('Brocado Cheddar')
    expect(wrapper.text()).toContain('23,00')
  })

  it('marks a sold-out product', async () => {
    const { wrapper } = await mountCard(makeProduct({ available: false }))

    expect(wrapper.text()).toContain('Esgotado')
    expect(wrapper.classes()).toContain('product-card-compact--sold-out')
  })

  it('shows quantity control when the product is already in the cart', async () => {
    const product = makeProduct({ id: 'product-1' })
    const { wrapper, pinia } = await mountCard(product)
    const cart = useCartStore(pinia)
    cart.add(makeCatalogProduct({ id: 'product-1' }), {}, [], '', 3)
    await wrapper.vm.$nextTick()

    expect(wrapper.get('.product-quantity-control__value').text()).toBe('3')
    expect(wrapper.classes()).toContain('product-card-compact--in-cart')
  })
})
