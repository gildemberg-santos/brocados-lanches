import { afterEach, describe, expect, it } from 'vitest'

import { applyCanonical, canonicalUrlForPath, isPublicCanonicalPath } from './canonical'

describe('canonical', () => {
  afterEach(() => {
    document.head.querySelector('link[rel="canonical"]')?.remove()
  })

  it('identifica apenas rotas públicas indexáveis', () => {
    expect(isPublicCanonicalPath('/')).toBe(true)
    expect(isPublicCanonicalPath('/cardapio')).toBe(true)
    expect(isPublicCanonicalPath('/contato')).toBe(true)
    expect(isPublicCanonicalPath('/carrinho')).toBe(false)
    expect(isPublicCanonicalPath('/admin/pedidos')).toBe(false)
  })

  it('monta URL canônica absoluta', () => {
    expect(canonicalUrlForPath('/cardapio')).toBe('https://brocados-lanches.onrender.com/cardapio')
  })

  it('aplica e remove canonical conforme a rota', () => {
    applyCanonical('/cardapio')
    expect(document.head.querySelector('link[rel="canonical"]')?.getAttribute('href')).toBe(
      'https://brocados-lanches.onrender.com/cardapio',
    )

    applyCanonical('/carrinho')
    expect(document.head.querySelector('link[rel="canonical"]')).toBeNull()
  })
})
