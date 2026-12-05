import { validateIntegrationToken } from './integrationToken'

export type WebhookFieldErrors = Record<'url' | 'token', string | undefined>

const MAX_URL_LENGTH = 2048

/** Validação de UX; o servidor continua sendo a fonte da verdade. */
export function validateWebhookInput(url: string, active: boolean, token = ''): WebhookFieldErrors {
  const urlError = validateUrl(url, active)
  return { url: urlError, token: validateIntegrationToken(token) }
}

function validateUrl(url: string, active: boolean): string | undefined {
  const value = url.trim()
  if (active && value.length === 0) {
    return 'Informe a URL do webhook ou desative a integração.'
  }
  if (value.length > MAX_URL_LENGTH) {
    return `A URL deve ter no máximo ${MAX_URL_LENGTH} caracteres.`
  }
  if (value.length > 0) {
    try {
      const parsed = new URL(value)
      if (!parsed.protocol) {
        return 'Informe uma URL absoluta, incluindo o esquema.'
      }
    } catch {
      return 'Informe uma URL absoluta, incluindo o esquema.'
    }
  }
  return undefined
}
