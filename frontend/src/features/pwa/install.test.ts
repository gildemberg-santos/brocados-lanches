import { beforeEach, describe, expect, it, vi } from 'vitest'

import {
  _resetPwaInstallState,
  canInstallPwa,
  dismissInstallPrompt,
  handleAppInstalled,
  handleBeforeInstallPrompt,
  isInstallDismissed,
  promptPwaInstall,
} from './install'

function makeEvent(outcome: 'accepted' | 'dismissed' = 'accepted') {
  return {
    preventDefault: vi.fn(),
    prompt: vi.fn().mockResolvedValue(undefined),
    userChoice: Promise.resolve({ outcome, platform: 'web' }),
  } as unknown as Event
}

describe('pwa install', () => {
  beforeEach(() => {
    localStorage.clear()
    _resetPwaInstallState()
    Object.defineProperty(window, 'matchMedia', {
      configurable: true,
      value: vi.fn().mockReturnValue({ matches: false }),
    })
  })

  it('captura beforeinstallprompt e permite instalar', async () => {
    const event = makeEvent('accepted')
    handleBeforeInstallPrompt(event)
    expect(canInstallPwa()).toBe(true)

    await expect(promptPwaInstall()).resolves.toBe('accepted')
    expect((event as unknown as { prompt: ReturnType<typeof vi.fn> }).prompt).toHaveBeenCalled()
    expect(canInstallPwa()).toBe(false)
  })

  it('dispensa o prompt e lembra a escolha', () => {
    expect(isInstallDismissed()).toBe(false)
    dismissInstallPrompt()
    expect(isInstallDismissed()).toBe(true)
  })

  it('marca como instalado no evento appinstalled', () => {
    handleBeforeInstallPrompt(makeEvent())
    expect(canInstallPwa()).toBe(true)
    handleAppInstalled()
    expect(canInstallPwa()).toBe(false)
  })
})
