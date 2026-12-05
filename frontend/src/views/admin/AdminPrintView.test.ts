import { createPinia, setActivePinia } from 'pinia'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import AdminPrintView from './AdminPrintView.vue'
import { fetchAdminPrint, updateAdminPrint } from '../../services/adminPrint'

vi.mock('../../services/adminPrint', () => ({
  fetchAdminPrint: vi.fn(),
  updateAdminPrint: vi.fn(),
}))

const settings = {
  url: 'http://127.0.0.1:9100/print',
  active: true,
  tokenConfigured: false,
  createdAt: '2026-12-04T12:00:00Z',
  updatedAt: '2026-12-04T12:00:00Z',
}

beforeEach(() => {
  setActivePinia(createPinia())
  vi.clearAllMocks()
  vi.mocked(fetchAdminPrint).mockResolvedValue(settings)
})

describe('AdminPrintView', () => {
  it('carrega a configuração existente', async () => {
    const wrapper = mount(AdminPrintView)
    await flushPromises()

    expect(wrapper.get('h1').text()).toBe('Impressão de pedidos')
    expect((wrapper.get('#print-url').element as HTMLInputElement).value).toBe(settings.url)
    const checkbox = wrapper.get('input[type="checkbox"]').element as HTMLInputElement
    expect(checkbox.checked).toBe(true)
    expect(wrapper.text()).toContain('Endpoint configurado')
  })

  it('salva a URL normalizada e o estado ativo', async () => {
    vi.mocked(updateAdminPrint).mockResolvedValue({
      ...settings,
      url: 'http://127.0.0.1:9200/print',
    })
    const wrapper = mount(AdminPrintView, {
      global: {
        stubs: {
          BaseButton: { template: '<button type="submit"><slot /></button>' },
        },
      },
    })
    await flushPromises()

    await wrapper.get('#print-url').setValue('  http://127.0.0.1:9200/print  ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(updateAdminPrint).toHaveBeenCalledWith({
      url: 'http://127.0.0.1:9200/print',
      active: true,
    })
    expect(wrapper.text()).toContain('salva com sucesso')
  })

  it('envia um token novo quando digitado', async () => {
    vi.mocked(updateAdminPrint).mockResolvedValue({ ...settings, tokenConfigured: true })
    const wrapper = mount(AdminPrintView, {
      global: {
        stubs: {
          BaseButton: { template: '<button type="submit"><slot /></button>' },
        },
      },
    })
    await flushPromises()

    await wrapper.get('#print-token').setValue('  segredo-local  ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(updateAdminPrint).toHaveBeenCalledWith({
      url: settings.url,
      active: true,
      token: 'segredo-local',
    })
  })

  it('remove o token salvo sem reenviar o segredo', async () => {
    vi.mocked(fetchAdminPrint).mockResolvedValue({ ...settings, tokenConfigured: true })
    vi.mocked(updateAdminPrint).mockResolvedValue({ ...settings, tokenConfigured: false })
    const wrapper = mount(AdminPrintView, {
      global: {
        stubs: {
          BaseButton: { template: '<button type="submit"><slot /></button>' },
        },
      },
    })
    await flushPromises()

    await wrapper.get('#print-clear-token').setValue(true)
    expect((wrapper.get('#print-token').element as HTMLInputElement).disabled).toBe(true)
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(updateAdminPrint).toHaveBeenCalledWith({
      url: settings.url,
      active: true,
      clearToken: true,
    })
  })

  it('bloqueia o envio quando ativo sem URL', async () => {
    const wrapper = mount(AdminPrintView, {
      global: {
        stubs: {
          BaseButton: { template: '<button type="submit"><slot /></button>' },
        },
      },
    })
    await flushPromises()

    await wrapper.get('#print-url').setValue('   ')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(updateAdminPrint).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('Informe a URL da impressão')
  })

  it('bloqueia token com espaço antes de chamar a API', async () => {
    const wrapper = mount(AdminPrintView, {
      global: {
        stubs: {
          BaseButton: { template: '<button type="submit"><slot /></button>' },
        },
      },
    })
    await flushPromises()

    await wrapper.get('#print-token').setValue('token inválido')
    await wrapper.get('form').trigger('submit')
    await flushPromises()

    expect(updateAdminPrint).not.toHaveBeenCalled()
    expect(wrapper.text()).toContain('não pode conter espaços')
  })

  it('mostra erro de carregamento com opção de tentar novamente', async () => {
    vi.mocked(fetchAdminPrint).mockRejectedValueOnce(new Error('offline'))
    const wrapper = mount(AdminPrintView)
    await flushPromises()

    expect(wrapper.text()).toContain('Não foi possível carregar')
  })
})
