import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import NotificationPermissionPrompt from './NotificationPermissionPrompt.vue'

const requestPermission = vi.fn()

vi.mock('../services/push', () => ({
  requestNotificationPermission: () => requestPermission(),
  supportsPush: () => true,
}))

vi.mock('../features/orders/notificationSound', () => ({
  unlockNotificationSound: vi.fn().mockResolvedValue(true),
}))

describe('NotificationPermissionPrompt', () => {
  beforeEach(() => {
    localStorage.clear()
    requestPermission.mockReset()
    Object.defineProperty(window, 'Notification', {
      configurable: true,
      value: { permission: 'default', requestPermission },
    })
  })

  afterEach(() => {
    vi.unstubAllGlobals()
    Reflect.deleteProperty(window as unknown as Record<string, unknown>, 'Notification')
  })

  it('mostra o prompt quando a permissão está pendente', async () => {
    const wrapper = mount(NotificationPermissionPrompt)
    await flushPromises()
    expect(wrapper.text()).toContain('Permitir notificações')
  })

  it('solicita permissão ao clicar e some quando concedida', async () => {
    requestPermission.mockResolvedValue('granted')
    const wrapper = mount(NotificationPermissionPrompt)
    await flushPromises()

    await wrapper.get('button.btn-primary').trigger('click')
    await flushPromises()

    expect(requestPermission).toHaveBeenCalled()
    expect(wrapper.find('button.btn-primary').exists()).toBe(false)
  })

  it('permite dispensar o prompt', async () => {
    const wrapper = mount(NotificationPermissionPrompt)
    await flushPromises()
    const buttons = wrapper.findAll('button')
    await buttons[1]!.trigger('click')

    expect(wrapper.text()).toBe('')
    expect(localStorage.getItem('brocados-notification-permission-dismissed')).toBe('1')
  })
})
