import { describe, expect, it } from 'vitest'

import { validatePrintInput } from './printForm'

describe('validatePrintInput', () => {
  it('exige URL quando a integração está ativa', () => {
    expect(validatePrintInput('   ', true).url).toContain('Informe a URL')
  })

  it('aceita inativa sem URL', () => {
    expect(validatePrintInput('', false).url).toBeUndefined()
  })

  it('aceita URL absoluta', () => {
    expect(validatePrintInput('http://127.0.0.1:9100/print', true).url).toBeUndefined()
  })

  it('rejeita caminho relativo', () => {
    expect(validatePrintInput('/print', true).url).toContain('URL absoluta')
  })

  it('rejeita URL longa demais', () => {
    expect(validatePrintInput(`http://host/${'a'.repeat(2048)}`, true).url).toContain('2048')
  })

  it('valida o token junto com a URL', () => {
    expect(validatePrintInput('http://127.0.0.1:9100/print', true, '').token).toBeUndefined()
    expect(validatePrintInput('http://127.0.0.1:9100/print', true, 'segredo').token).toBeUndefined()
    expect(validatePrintInput('http://127.0.0.1:9100/print', true, 'com espaço').token).toContain(
      'não pode conter espaços',
    )
  })
})
