import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import BrandLogo from './BrandLogo.vue'

describe('BrandLogo', () => {
  it('renderiza o svg da logo com tamanho configurável', () => {
    const wrapper = mount(BrandLogo, { props: { size: 40 } })
    const svg = wrapper.get('svg')
    expect(svg.attributes('width')).toBe('40')
    expect(svg.attributes('height')).toBe('40')
    expect(svg.attributes('aria-hidden')).toBe('true')
  })
})
