import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import AppIcon from './AppIcon.vue'

describe('AppIcon', () => {
  it('renderiza ícone conhecido', () => {
    const wrapper = mount(AppIcon, { props: { name: 'cart' } })
    expect(wrapper.find('svg').exists()).toBe(true)
    expect(wrapper.find('circle').exists()).toBe(true)
  })

  it('renderiza fallback para nome desconhecido', () => {
    const wrapper = mount(AppIcon, { props: { name: 'desconhecido' } })
    expect(wrapper.find('svg').exists()).toBe(true)
  })
})
