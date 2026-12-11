import { beforeEach, describe, expect, it, vi } from 'vitest'

import {
  clearNotificationPermissionDismissed,
  dismissNotificationPermissionPrompt,
  isNotificationPermissionDismissed,
  shouldPromptNotificationPermission,
} from './permissions'

describe('notification permissions prompt state', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.unstubAllGlobals()
  })

  it('marca e limpa o descarte do prompt', () => {
    expect(isNotificationPermissionDismissed()).toBe(false)
    dismissNotificationPermissionPrompt()
    expect(isNotificationPermissionDismissed()).toBe(true)
    clearNotificationPermissionDismissed()
    expect(isNotificationPermissionDismissed()).toBe(false)
  })

  it('só pede permissão quando Notification está em default e não foi dispensado', () => {
    vi.stubGlobal('Notification', { permission: 'default', requestPermission: vi.fn() })
    expect(shouldPromptNotificationPermission()).toBe(true)

    dismissNotificationPermissionPrompt()
    expect(shouldPromptNotificationPermission()).toBe(false)
  })

  it('não pede permissão quando já foi concedida, negada ou indisponível', () => {
    vi.stubGlobal('Notification', { permission: 'granted', requestPermission: vi.fn() })
    expect(shouldPromptNotificationPermission()).toBe(false)

    vi.stubGlobal('Notification', { permission: 'denied', requestPermission: vi.fn() })
    expect(shouldPromptNotificationPermission()).toBe(false)

    vi.unstubAllGlobals()
    const original = Object.getOwnPropertyDescriptor(window, 'Notification')
    Object.defineProperty(window, 'Notification', { configurable: true, value: undefined })
    expect(shouldPromptNotificationPermission()).toBe(false)
    if (original) Object.defineProperty(window, 'Notification', original)
  })
})
