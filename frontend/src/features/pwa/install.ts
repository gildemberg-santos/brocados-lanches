/**
 * Captura o evento `beforeinstallprompt` para oferecer instalação do PWA.
 * O navegador só dispara o evento quando o app é instalável; em iOS Safari a
 * instalação é manual (Compartilhar > Adicionar à Tela de Início).
 */

export interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed'; platform: string }>
}

const DISMISSED_KEY = 'brocados-pwa-install-dismissed'

type Listener = () => void

let deferredPrompt: BeforeInstallPromptEvent | null = null
let installed = false
const listeners = new Set<Listener>()

function notify(): void {
  for (const listener of listeners) listener()
}

function isStandalone(): boolean {
  if (typeof window === 'undefined') return false
  const mediaStandalone =
    typeof window.matchMedia === 'function' &&
    window.matchMedia('(display-mode: standalone)').matches
  const iosStandalone = (navigator as unknown as { standalone?: boolean }).standalone === true
  return mediaStandalone || iosStandalone
}

export function canInstallPwa(): boolean {
  return !installed && !isStandalone() && deferredPrompt !== null
}

export function isPwaInstalled(): boolean {
  return installed || isStandalone()
}

export function isInstallDismissed(): boolean {
  if (typeof localStorage === 'undefined') return false
  try {
    return localStorage.getItem(DISMISSED_KEY) === '1'
  } catch {
    return false
  }
}

export function dismissInstallPrompt(): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(DISMISSED_KEY, '1')
  } catch {
    // noop
  }
  notify()
}

export function clearInstallDismissed(): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.removeItem(DISMISSED_KEY)
  } catch {
    // noop
  }
}

export async function promptPwaInstall(): Promise<'accepted' | 'dismissed' | 'unavailable'> {
  const promptEvent = deferredPrompt
  if (!promptEvent) return 'unavailable'
  deferredPrompt = null
  notify()
  await promptEvent.prompt()
  try {
    const choice = await promptEvent.userChoice
    if (choice.outcome === 'accepted') {
      installed = true
    }
    notify()
    return choice.outcome
  } catch {
    notify()
    return 'dismissed'
  }
}

export function subscribePwaInstall(listener: Listener): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function handleBeforeInstallPrompt(event: Event): void {
  event.preventDefault()
  deferredPrompt = event as BeforeInstallPromptEvent
  notify()
}

export function handleAppInstalled(): void {
  installed = true
  deferredPrompt = null
  notify()
}

export function installPwaListeners(): void {
  if (typeof window === 'undefined') return
  window.addEventListener('beforeinstallprompt', handleBeforeInstallPrompt)
  window.addEventListener('appinstalled', handleAppInstalled)
}

// Test helper
export function _resetPwaInstallState(): void {
  deferredPrompt = null
  installed = false
  listeners.clear()
}
