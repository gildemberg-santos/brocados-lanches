import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import CountBadge from './CountBadge.vue'

describe('CountBadge', () => {
  it('renderiza a contagem quando maior que zero', () => {
    const wrapper = mount(CountBadge, { props: { count: 3 } })
    expect(wrapper.get('.count-badge').text()).toBe('3')
    expect(wrapper.attributes('aria-hidden')).toBe('true')
  })

  it('não renderiza quando a contagem é zero', () => {
    const wrapper = mount(CountBadge, { props: { count: 0 } })
    expect(wrapper.find('.count-badge').exists()).toBe(false)
  })
})
