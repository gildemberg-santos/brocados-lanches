const SITE_URL = (import.meta.env.VITE_SITE_URL ?? 'https://brocados-lanches.onrender.com').replace(
  /\/$/,
  '',
)

const PUBLIC_ROUTES = new Set([
  '/',
  '/cardapio',
  '/contato',
  '/privacidade',
  '/termos',
  '/creditos',
])

export function canonicalUrlForPath(path: string): string {
  const normalized = path === '' ? '/' : path
  return `${SITE_URL}${normalized.startsWith('/') ? normalized : `/${normalized}`}`
}

export function isPublicCanonicalPath(path: string): boolean {
  return PUBLIC_ROUTES.has(path)
}

export function applyCanonical(path: string): void {
  if (typeof document === 'undefined') return

  let link = document.head.querySelector<HTMLLinkElement>('link[rel="canonical"]')
  if (!isPublicCanonicalPath(path)) {
    link?.remove()
    return
  }

  if (!link) {
    link = document.createElement('link')
    link.rel = 'canonical'
    document.head.appendChild(link)
  }
  link.href = canonicalUrlForPath(path)
}
