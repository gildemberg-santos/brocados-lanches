import { beforeEach, describe, expect, it, vi } from 'vitest'

import {
  _resetPwaInstallState,
  canInstallPwa,
  canInstallPwaForManifest,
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

  it('dispensa o prompt e lembra a escolha por escopo', () => {
    expect(isInstallDismissed('public')).toBe(false)
    expect(isInstallDismissed('admin')).toBe(false)
    dismissInstallPrompt('admin')
    expect(isInstallDismissed('admin')).toBe(true)
    expect(isInstallDismissed('public')).toBe(false)
  })

  it('marca como instalado no evento appinstalled', () => {
    handleBeforeInstallPrompt(makeEvent())
    expect(canInstallPwa()).toBe(true)
    handleAppInstalled()
    expect(canInstallPwa()).toBe(false)
  })

  it('só oferece o manifest do contexto atual', () => {
    handleBeforeInstallPrompt(makeEvent())
    window.history.pushState({}, '', '/')
    expect(canInstallPwaForManifest('/manifest.webmanifest')).toBe(true)
    expect(canInstallPwaForManifest('/manifest-admin.webmanifest')).toBe(false)

    window.history.pushState({}, '', '/admin/pedidos')
    expect(canInstallPwaForManifest('/manifest.webmanifest')).toBe(false)
    expect(canInstallPwaForManifest('/manifest-admin.webmanifest')).toBe(true)
  })
})
