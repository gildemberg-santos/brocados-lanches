import { describe, expect, it } from 'vitest'

import { supportsPush } from './push'

describe('push service', () => {
  it('detecta ausência de suporte no ambiente de teste', () => {
    expect(supportsPush()).toBe(false)
  })
})
