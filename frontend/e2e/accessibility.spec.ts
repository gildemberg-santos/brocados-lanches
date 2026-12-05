import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page, type Playwright } from '@playwright/test'

import { ensureAdminApi, type AdminCredentials } from './helpers/api'

const A11Y_OPERATOR: AdminCredentials = {
  name: 'Operador Acessibilidade E2E',
  email: 'acessibilidade@teste.local',
  password: 'senha-de-teste-12345',
  role: 'operator',
}

async function expectNoSeriousViolations(page: Page): Promise<void> {
  const results = await new AxeBuilder({ page })
    // Regras de contraste/cor podem exigir calibração visual; o gate principal aqui
    // é estrutura semântica, nomes acessíveis, labels e navegação por teclado.
    .disableRules(['color-contrast'])
    .analyze()

  const serious = results.violations.filter((violation) =>
    ['serious', 'critical'].includes(violation.impact ?? ''),
  )

  expect(serious, JSON.stringify(serious, null, 2)).toEqual([])
}

async function loginAs(page: Page, playwright: Playwright, user: AdminCredentials): Promise<void> {
  const context = await ensureAdminApi(playwright, user)
  await context.dispose()
  await page.goto('/admin/login')
  await page.getByLabel('E-mail').fill(user.email)
  await page.getByLabel('Senha').fill(user.password)
  await page.getByRole('button', { name: 'Entrar' }).click()
  await expect(page).toHaveURL(/\/admin$/)
}

test('páginas públicas críticas não têm violações axe sérias', async ({ page }) => {
  const routes = ['/', '/cardapio', '/carrinho', '/contato', '/privacidade', '/termos', '/creditos']

  for (const route of routes) {
    await page.goto(route)
    await page.locator('#conteudo').waitFor()
    await expectNoSeriousViolations(page)
  }
})

test('login administrativo não tem violações axe sérias', async ({ page }) => {
  await page.goto('/admin/login')
  await page.locator('#conteudo').waitFor()
  await expectNoSeriousViolations(page)
})

test('páginas administrativas autenticadas não têm violações axe sérias', async ({
  page,
  playwright,
}) => {
  await loginAs(page, playwright, A11Y_OPERATOR)

  const routes = ['/admin', '/admin/pedidos', '/admin/produtos', '/admin/categorias']

  for (const route of routes) {
    await page.goto(route)
    await page.locator('#conteudo').waitFor()
    await expectNoSeriousViolations(page)
  }
})
