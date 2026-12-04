import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import AdminNavIcon from './AdminNavIcon.vue'

describe('AdminNavIcon', () => {
  it('renderiza um svg para item conhecido', () => {
    const wrapper = mount(AdminNavIcon, { props: { name: 'admin-orders' } })
    expect(wrapper.find('svg').exists()).toBe(true)
    expect(wrapper.find('path').exists()).toBe(true)
  })

  it('renderiza fallback para item desconhecido', () => {
    const wrapper = mount(AdminNavIcon, { props: { name: 'unknown' } })
    expect(wrapper.find('circle').exists()).toBe(true)
  })
})
