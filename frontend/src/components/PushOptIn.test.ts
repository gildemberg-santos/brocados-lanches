import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'

import PushOptIn from './PushOptIn.vue'

describe('PushOptIn', () => {
  it('não renderiza quando push não é suportado', () => {
    const wrapper = mount(PushOptIn, { props: { mode: 'public', accessToken: 'token' } })
    expect(wrapper.text()).toBe('')
  })
})
