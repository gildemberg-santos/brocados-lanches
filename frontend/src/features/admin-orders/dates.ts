/** Fuso usado pela operação e pelos filtros de data do painel. */
export const ORDER_FILTER_TIME_ZONE = 'America/Fortaleza'

function datePart(parts: Intl.DateTimeFormatPart[], type: Intl.DateTimeFormatPartTypes): string {
  return parts.find((part) => part.type === type)?.value ?? ''
}

/**
 * Data de hoje (`YYYY-MM-DD`) no fuso da operação, independentemente do fuso do
 * navegador. É o formato aceito por `from`/`to` na API administrativa.
 */
export function todayInStoreTimezone(now: Date = new Date()): string {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: ORDER_FILTER_TIME_ZONE,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).formatToParts(now)
  return `${datePart(parts, 'year')}-${datePart(parts, 'month')}-${datePart(parts, 'day')}`
}

/** Filtro padrão do painel: apenas o dia de hoje na operação. */
export function defaultOrderDateFilters(now: Date = new Date()): { from: string; to: string } {
  const today = todayInStoreTimezone(now)
  return { from: today, to: today }
}
