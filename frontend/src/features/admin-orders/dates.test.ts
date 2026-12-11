import { describe, expect, it } from 'vitest'

import { defaultOrderDateFilters, todayInStoreTimezone } from './dates'

describe('datas dos filtros do painel', () => {
  it('usa o fuso da operação mesmo quando o navegador está em outro dia', () => {
    expect(todayInStoreTimezone(new Date('2026-12-11T02:00:00Z'))).toBe('2026-12-10')
    expect(todayInStoreTimezone(new Date('2026-12-11T03:00:00Z'))).toBe('2026-12-11')
    expect(todayInStoreTimezone(new Date('2026-12-11T23:59:59Z'))).toBe('2026-12-11')
    expect(todayInStoreTimezone(new Date('2026-12-12T02:59:59Z'))).toBe('2026-12-11')
  })

  it('preenche os dois limites com o dia de hoje', () => {
    const now = new Date('2026-12-11T15:00:00Z')
    expect(defaultOrderDateFilters(now)).toEqual({ from: '2026-12-11', to: '2026-12-11' })
  })
})
