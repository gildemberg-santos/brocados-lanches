import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { _resetPwaInstallState, handleBeforeInstallPrompt } from '../features/pwa/install'
import PwaInstallPrompt from './PwaInstallPrompt.vue'

function installEvent(outcome: 'accepted' | 'dismissed' = 'accepted') {
  return {
    preventDefault: vi.fn(),
    prompt: vi.fn().mockResolvedValue(undefined),
    userChoice: Promise.resolve({ outcome, platform: 'web' }),
  } as unknown as Event
}

describe('PwaInstallPrompt', () => {
  beforeEach(() => {
    localStorage.clear()
    _resetPwaInstallState()
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
  })

  afterEach(() => {
    _resetPwaInstallState()
  })

  it('mostra o botão quando o navegador libera instalação', async () => {
    const wrapper = mount(PwaInstallPrompt)
    handleBeforeInstallPrompt(installEvent())
    await flushPromises()
    expect(wrapper.text()).toContain('Instalar app')
  })

  it('chama o prompt de instalação', async () => {
    const event = installEvent('accepted')
    const wrapper = mount(PwaInstallPrompt)
    handleBeforeInstallPrompt(event)
    await flushPromises()

    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect((event as unknown as { prompt: ReturnType<typeof vi.fn> }).prompt).toHaveBeenCalled()
    expect(wrapper.text()).not.toContain('Instalar app')
  })
})
