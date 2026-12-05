import { describe, expect, it } from 'vitest'

import { MAX_INTEGRATION_TOKEN_LENGTH, validateIntegrationToken } from './integrationToken'

describe('validateIntegrationToken', () => {
  it('aceita token vazio como "manter o atual"', () => {
    expect(validateIntegrationToken('')).toBeUndefined()
    expect(validateIntegrationToken('   ')).toBeUndefined()
  })

  it('aceita token comum', () => {
    expect(validateIntegrationToken('segredo-local_123')).toBeUndefined()
  })

  it('rejeita espaços e caracteres de controle', () => {
    expect(validateIntegrationToken('token com espaço')).toContain('não pode conter espaços')
    expect(validateIntegrationToken('token\nquebrado')).toContain('não pode conter espaços')
    expect(validateIntegrationToken('token\u0000nulo')).toContain('não pode conter espaços')
  })

  it('rejeita token longo demais', () => {
    expect(validateIntegrationToken('a'.repeat(MAX_INTEGRATION_TOKEN_LENGTH + 1))).toContain(
      String(MAX_INTEGRATION_TOKEN_LENGTH),
    )
  })
})
