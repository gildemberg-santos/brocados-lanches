import { defineStore } from 'pinia'
import { ref } from 'vue'

import { adminCatalogErrorMessage } from '../features/admin-catalog/errors'
import { fetchAdminPrint, updateAdminPrint } from '../services/adminPrint'
import type { AdminPrintInput, AdminPrintSettings } from '../types/adminPrint'

export type AdminPrintState = 'idle' | 'loading' | 'success' | 'error'

export const useAdminPrintStore = defineStore('adminPrint', () => {
  const state = ref<AdminPrintState>('idle')
  const settings = ref<AdminPrintSettings | null>(null)
  const error = ref('')
  const saving = ref(false)
  const saveError = ref('')
  const saveSuccess = ref('')

  async function load(): Promise<void> {
    state.value = 'loading'
    error.value = ''
    try {
      settings.value = await fetchAdminPrint()
      state.value = 'success'
    } catch (cause: unknown) {
      settings.value = null
      error.value = adminCatalogErrorMessage(cause, 'load')
      state.value = 'error'
    }
  }

  async function save(input: AdminPrintInput): Promise<boolean> {
    saving.value = true
    saveError.value = ''
    saveSuccess.value = ''
    try {
      settings.value = await updateAdminPrint(input)
      saveSuccess.value = 'Integração de impressão salva com sucesso.'
      return true
    } catch (cause: unknown) {
      saveError.value = adminCatalogErrorMessage(cause, 'save')
      return false
    } finally {
      saving.value = false
    }
  }

  return { state, settings, error, saving, saveError, saveSuccess, load, save }
})
