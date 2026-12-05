import AxeBuilder from '@axe-core/playwright'
import { expect, test, type Page } from '@playwright/test'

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
