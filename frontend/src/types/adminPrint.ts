/** Configuração do webhook de impressão de pedidos. */
export interface AdminPrintSettings {
  url: string
  active: boolean
  /** Indica que existe token gravado; o segredo nunca é devolvido pela API. */
  tokenConfigured: boolean
  createdAt: string
  updatedAt: string
}

export interface AdminPrintInput {
  url: string
  active: boolean
  /** Novo token opcional. Vazio preserva o segredo atual. */
  token?: string
  /** Remove o token gravado; tem precedência sobre `token`. */
  clearToken?: boolean
}

/** Resultado do envio manual de um pedido para a extensão de impressão. */
export interface AdminPrintResult {
  orderNumber: number
  status: string
  printedAt: string
}
