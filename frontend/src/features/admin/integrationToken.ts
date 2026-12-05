export const MAX_INTEGRATION_TOKEN_LENGTH = 512

const INVALID_TOKEN_CHARACTERS = /[\s\u0000-\u001f\u007f]/

/**
 * Validação de UX do token das integrações de saída. O servidor continua sendo
 * a fonte da verdade; aqui só evitamos um cabeçalho Authorization inválido.
 * Token vazio é permitido e significa "manter o segredo atual".
 */
export function validateIntegrationToken(token: string): string | undefined {
  const value = token.trim()
  if (value.length === 0) {
    return undefined
  }
  if (value.length > MAX_INTEGRATION_TOKEN_LENGTH) {
    return `O token deve ter no máximo ${MAX_INTEGRATION_TOKEN_LENGTH} caracteres.`
  }
  if (INVALID_TOKEN_CHARACTERS.test(value)) {
    return 'O token não pode conter espaços ou caracteres de controle.'
  }
  return undefined
}
