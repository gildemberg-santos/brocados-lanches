import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import ProductQuantityControl from './ProductQuantityControl.vue'

describe('ProductQuantityControl', () => {
  it('renderiza quantidade e emite aumentar/diminuir', async () => {
    const wrapper = mount(ProductQuantityControl, {
      props: { quantity: 2, productName: 'Brocado' },
    })

    expect(wrapper.get('.product-quantity-control__value').text()).toBe('2')
    await wrapper.get('[aria-label="Diminuir Brocado no carrinho"]').trigger('click')
    await wrapper.get('[aria-label="Aumentar Brocado no carrinho"]').trigger('click')

    expect(wrapper.emitted('decrease')).toHaveLength(1)
    expect(wrapper.emitted('increase')).toHaveLength(1)
  })

  it('usa rótulo de personalizar quando não é adição rápida', () => {
    const wrapper = mount(ProductQuantityControl, {
      props: { quantity: 1, productName: 'Brocado', canQuickAdd: false },
    })

    expect(wrapper.find('[aria-label="Personalizar Brocado"]').exists()).toBe(true)
  })

  it('não renderiza quando quantidade é zero', () => {
    const wrapper = mount(ProductQuantityControl, {
      props: { quantity: 0, productName: 'Brocado' },
    })

    expect(wrapper.find('.product-quantity-control').exists()).toBe(false)
  })
})
