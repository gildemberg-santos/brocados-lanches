/**
 * Captura o evento `beforeinstallprompt` para oferecer instalação do PWA.
 * O navegador só dispara o evento quando o app é instalável; em iOS Safari a
 * instalação é manual (Compartilhar > Adicionar à Tela de Início).
 */

export interface BeforeInstallPromptEvent extends Event {
  prompt: () => Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed'; platform: string }>
}

const DISMISSED_KEY_PREFIX = 'brocados-pwa-install-dismissed'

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

function matchesManifestScope(manifestHref: string): boolean {
  if (typeof window === 'undefined') return true
  const path = window.location.pathname
  if (manifestHref.includes('manifest-admin')) {
    return path === '/admin' || path.startsWith('/admin/')
  }
  return !(path === '/admin' || path.startsWith('/admin/'))
}

export function canInstallPwaForManifest(manifestHref: string): boolean {
  return canInstallPwa() && matchesManifestScope(manifestHref)
}

export type PwaScope = 'public' | 'admin'

function dismissedKey(scope: string): string {
  return `${DISMISSED_KEY_PREFIX}:${scope}`
}

export function isInstallDismissed(scope = 'public'): boolean {
  if (typeof localStorage === 'undefined') return false
  try {
    return localStorage.getItem(dismissedKey(scope)) === '1'
  } catch {
    return false
  }
}

export function dismissInstallPrompt(scope = 'public'): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(dismissedKey(scope), '1')
  } catch {
    // noop
  }
  notify()
}

export function clearInstallDismissed(scope = 'public'): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.removeItem(dismissedKey(scope))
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
