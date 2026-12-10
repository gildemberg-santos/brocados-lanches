# Design System — Brocados Lanches

**Versão:** 2.5  
**Fonte de verdade:** `tokens.css` (variáveis CSS) e `tokens.json` (consumo por ferramentas).  
**Referência visual:** `brocados-lanches-design-system-v2.5.html`.

---

## 1. Regra do projeto

Nenhuma tela, componente ou estilo pode criar cor, fonte, escala, espaçamento ou padrão visual fora deste design system.

- Use os tokens de `tokens.css`; não escreva hex, `rgb()` ou `hsl()` no frontend.
- Use Tailwind compilado e o tema derivado dos tokens; CDN é proibido.
- Bebas Neue e Inter são self-hosted em produção; Google Fonts via CDN é proibido.
- O protótipo HTML é referência visual e funcional, não código de produção.
- Alterar token, componente ou padrão visual exige aprovação de design e atualização de `tokens.css` e `tokens.json` juntos.

---

## 2. Validação obrigatória

```bash
make design-check
```

O validador `scripts/check_design_system.py` confere:

- consistência entre `tokens.css` e `tokens.json`;
- presença de `tokens.css` e `tokens.json` no contexto dos Dockerfiles que compilam o frontend;
- cores literais (`#...`, `rgb`, `rgba`, `hsl`, `hsla`) em `frontend/`;
- Tailwind CDN e Google Fonts CDN em `frontend/`.

O mesmo check roda no hook `.githooks/pre-commit`. Nenhum commit passa sem ele.

---

## 3. Logo e ícones do PWA

O desenho do hambúrguer usado em `BrandLogo.vue` é a marca da loja. A versão
vetorial standalone fica em `frontend/public/icons/logo.svg` e também serve de
favicon; os caminhos `d` dos dois arquivos precisam ser idênticos, e o
`check_pwa_icons` falha se houver divergência.

Os ícones do PWA (`icon-192.png`, `icon-512.png` e `icon-maskable-512.png`) são
artefatos versionados. Não edite os PNGs à mão:

```bash
make icons        # regera a partir do SVG (exige ImageMagick)
make icons-check  # valida tamanho, opacidade, cores e zona segura
```

O gerador usa `--brand-neon` da arte e `--bg-primary` no fundo, ambos lidos de
`tokens.css`. A arte cobre 72% do lado nos ícones normais e 54% no maskable,
para caber no círculo seguro de 80%; o fundo é opaco e o antialiasing precisa
gerar dezenas de tons, nunca uma arte chapada de duas cores.

---

## 4. Mudanças no design system

1. Obtenha aprovação de design antes de alterar tokens, componentes ou identidade.
2. Atualize `tokens.css` e `tokens.json` na mesma alteração.
3. Atualize a documentação afetada (`AGENTS.md` e este arquivo).
4. Rode `make design-check`, `make docs-check` e `make test`.
5. Registre a mudança no commit e no PR, com evidência visual quando houver UI.
