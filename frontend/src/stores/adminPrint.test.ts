import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '../services/http'
import * as api from '../services/adminPrint'
import { useAdminPrintStore } from './adminPrint'

describe('store de impressão administrativa', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
  })

  it('carrega a configuração', async () => {
    const fetchSpy = vi.spyOn(api, 'fetchAdminPrint').mockResolvedValue({
      url: 'http://127.0.0.1:9100/print',
      active: true,
      tokenConfigured: false,
      createdAt: '2026-12-04T12:00:00Z',
      updatedAt: '2026-12-04T12:00:00Z',
    })
    const store = useAdminPrintStore()

    await store.load()

    expect(store.state).toBe('success')
    expect(store.settings?.active).toBe(true)
    fetchSpy.mockRestore()
  })

  it('transforma erro de permissão em mensagem amigável', async () => {
    const fetchSpy = vi
      .spyOn(api, 'fetchAdminPrint')
      .mockRejectedValue(new ApiError(403, 'FORBIDDEN', 'negado'))
    const store = useAdminPrintStore()

    await store.load()

    expect(store.state).toBe('error')
    expect(store.error).toContain('permissão')
    fetchSpy.mockRestore()
  })

  it('salva a configuração e mantém o estado de sucesso', async () => {
    const updateSpy = vi.spyOn(api, 'updateAdminPrint').mockResolvedValue({
      url: 'http://127.0.0.1:9100/print',
      active: true,
      tokenConfigured: false,
      createdAt: '2026-12-04T12:00:00Z',
      updatedAt: '2026-12-04T12:00:00Z',
    })
    const store = useAdminPrintStore()

    const saved = await store.save({ url: 'http://127.0.0.1:9100/print', active: true })

    expect(saved).toBe(true)
    expect(updateSpy).toHaveBeenCalledWith({ url: 'http://127.0.0.1:9100/print', active: true })
    expect(store.saveSuccess).toContain('sucesso')
    expect(store.settings?.url).toBe('http://127.0.0.1:9100/print')
    updateSpy.mockRestore()
  })

  it('reverte o estado de salvamento em caso de falha', async () => {
    const updateSpy = vi
      .spyOn(api, 'updateAdminPrint')
      .mockRejectedValue(new ApiError(422, 'VALIDATION_ERROR', 'inválido'))
    const store = useAdminPrintStore()

    const saved = await store.save({ url: '', active: true })

    expect(saved).toBe(false)
    expect(store.saving).toBe(false)
    expect(store.saveError).not.toBe('')
    updateSpy.mockRestore()
  })
})
