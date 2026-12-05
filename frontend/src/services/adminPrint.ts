import { getData, patchData, postData } from './http'
import type { AdminPrintInput, AdminPrintResult, AdminPrintSettings } from '../types/adminPrint'

const BASE_PATH = '/api/v1/admin/integrations/print'

export function fetchAdminPrint(): Promise<AdminPrintSettings> {
  return getData<AdminPrintSettings>(BASE_PATH)
}

export function updateAdminPrint(input: AdminPrintInput): Promise<AdminPrintSettings> {
  return patchData<AdminPrintSettings>(BASE_PATH, input)
}

/** Reenvia um pedido já persistido para a extensão de impressão. */
export function printAdminOrder(id: string): Promise<AdminPrintResult> {
  return postData<AdminPrintResult>(`/api/v1/admin/orders/${encodeURIComponent(id)}/print`, {})
}
