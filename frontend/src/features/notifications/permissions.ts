const DISMISSED_KEY = 'brocados-notification-permission-dismissed'

export function isNotificationPermissionDismissed(): boolean {
  if (typeof localStorage === 'undefined') return false
  try {
    return localStorage.getItem(DISMISSED_KEY) === '1'
  } catch {
    return false
  }
}

export function dismissNotificationPermissionPrompt(): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.setItem(DISMISSED_KEY, '1')
  } catch {
    // Ignora falha de armazenamento; o prompt só voltará nesta sessão.
  }
}

export function clearNotificationPermissionDismissed(): void {
  if (typeof localStorage === 'undefined') return
  try {
    localStorage.removeItem(DISMISSED_KEY)
  } catch {
    // noop
  }
}

export function shouldPromptNotificationPermission(): boolean {
  if (typeof window === 'undefined' || !('Notification' in window)) return false
  if (typeof Notification === 'undefined' || !Notification) return false
  if (Notification.permission !== 'default') return false
  return !isNotificationPermissionDismissed()
}
