# 15 — Planejamento de instalação do PWA

**Versão:** 1.0  
**Atualizado em:** 10/12/2026  
**Status:** planejamento; nenhuma alteração de código de produto foi feita.  
**Decisão relacionada:** D-064 (PWA instalável e Web Push); a aprovação deste plano deve gerar uma decisão nova em `13-decisoes-e-pendencias.md`.

---

## 1. Objetivo

Definir como a Brocados Lanches é instalada como PWA em Android, iOS/iPadOS e desktop, o que já está pronto, o que falta para a instalação ser confiável e descobrível, e em que ordem implementar.

Este documento é **planejamento**. Nenhum arquivo de código foi alterado por ele; as tarefas abaixo estão prontas para virar implementação após aprovação.

**Fora de escopo aqui:** implementação, mudança de stack, criação de app nativo, publicação em lojas de aplicativos e novos dados de negócio.

---

## 2. Estado atual

| Item | Arquivo | Situação |
|---|---|---|
| Manifest com `name`, `short_name`, `start_url`, `scope`, `display: standalone` | `../frontend/public/manifest.webmanifest` | Pronto |
| Ícones 192, 512 e maskable 512, gerados do logo | `../frontend/public/icons/` | Pronto, validado por `make icons-check` |
| Registro do service worker no boot | `../frontend/src/main.ts` | Pronto |
| Service worker com `push` e `notificationclick` | `../frontend/public/sw.js` | Parcial (só push) |
| Headers de `sw.js` e `manifest.webmanifest` | `../frontend/nginx.conf` | Pronto (`no-cache`, MIME correto, CSP) |
| CSP com `worker-src 'self'` e `manifest-src 'self'` | `../frontend/csp.ts` e nginx | Pronto |
| `viewport-fit=cover`, safe-area, `100dvh` | `../frontend/index.html` e D-056 | Pronto |
| `apple-touch-icon` e favicons | `../frontend/index.html` | Parcial (usa 192 PNG) |
| Opt-in de notificações | `../frontend/src/components/PushOptIn.vue` | Pronto |

### 2.1 Lacunas

| ID | Lacuna | Impacto | Severidade |
|---|---|---|---|
| G1 | `sw.js` não tem handler de `fetch` | Alguns navegadores usam o handler como critério de instalabilidade; sem ele o prompt pode não aparecer | Alta |
| G2 | Nenhuma captura de `beforeinstallprompt` e nenhuma UI de instalação | Instalação depende de o usuário achar o menu do navegador | Alta |
| G3 | Sem instruções específicas para iOS | Safari não dispara `beforeinstallprompt`; usuário do iPhone não descobre o fluxo | Alta |
| G4 | Manifest sem `id`, `orientation`, `categories` e `screenshots` | Sem `id` estável o Chrome pode tratar origens diferentes do mesmo app como apps distintos; sem screenshots não há bottom sheet rico no Android | Média |
| G5 | Falta ícone 180×180 e metas `apple-mobile-web-app-*` | Ícone e modo standalone no iOS ficam genéricos | Média |
| G6 | Service worker não cacheia o app shell | App instalado sem rede mostra erro do navegador (não impede instalar) | Baixa |
| G7 | Nenhum teste cobre manifest, registro do SW ou fluxo de instalação | Regressão silenciosa | Média |

---

## 3. Instalação manual hoje

Pré-requisitos: HTTPS em produção (o deploy atual é `https://brocados-lanches.onrender.com`) ou `localhost` em desenvolvimento. A instalação não funciona em HTTP simples. Em desenvolvimento por túnel, o host precisa estar na allowlist de `../frontend/vite.config.ts` e o túnel precisa ser HTTPS.

### 3.1 Android — Chrome, Edge e Samsung Internet

1. Abrir o site no navegador.
2. Menu `⋮` → **Instalar app** ou **Adicionar à tela inicial**.
3. Confirmar no diálogo do sistema.
4. O app abre em modo standalone, sem barra do navegador.

Se o item "Instalar app" não aparecer, verificar em DevTools → **Application → Manifest** se o navegador considera a página instalável. A causa mais provável hoje é G1.

### 3.2 iPhone e iPad — Safari

1. Abrir o site **no Safari** (Chrome e Firefox no iOS não instalam PWA).
2. Tocar em **Compartilhar**.
3. Escolher **Adicionar à Tela de Início** e confirmar.

No iOS, notificações push só funcionam **depois** da instalação (iOS 16.4+) e após o usuário conceder permissão pelo botão de notificações. O botão atual de `PushOptIn.vue` atende esse fluxo quando o app já está instalado.

### 3.3 Desktop — Chrome e Edge

1. Abrir o site.
2. Usar o ícone de instalação na barra de endereço ou o menu → **Instalar Brocados Lanches**.
3. O app abre em janela própria.

### 3.4 Verificação técnica

- DevTools → **Application → Manifest**: ícones, `start_url`, `scope` e status de instalabilidade.
- DevTools → **Application → Service Workers**: registro ativo em `/sw.js` com escopo `/`.
- Em dispositivo: confirmar `window.matchMedia('(display-mode: standalone)').matches` quando aberto pelo ícone instalado.
- Confirmar que `sw.js` e `manifest.webmanifest` respondem sem cache antigo (`Cache-Control: no-cache`).

---

## 4. Requisitos de instalabilidade

Checklist que a aplicação precisa cumprir em cada navegador-alvo:

- [ ] Origem segura (HTTPS ou `localhost`).
- [ ] Manifest servido com MIME `application/manifest+json`.
- [ ] `name`/`short_name`, `start_url`, `scope` e `display` em `fullscreen`, `standalone` ou `minimal-ui`.
- [ ] Ícones de 192×192 e 512×512, com variante `maskable`.
- [ ] Service worker registrado com escopo da origem.
- [ ] Handler de `fetch` no service worker (verificar critério vigente de cada navegador antes de fechar a Fase A).
- [ ] App ainda não instalado e domínio com engajamento suficiente.
- [ ] No iOS: metadados `apple-mobile-web-app-*` e ícone `apple-touch-icon` adequado.

A lista de critérios do Chrome muda com o tempo; a Fase D inclui verificação manual no navegador-alvo, não apenas teste automatizado.

---

## 5. Fases e tarefas

### Fase A — Conformidade de instalabilidade (P0)

Objetivo: garantir que o prompt de instalação apareça nos navegadores suportados, sem mudar o comportamento atual.

| ID | Tarefa | Arquivos | Teste/validação |
|---|---|---|---|
| A1 | Adicionar handler de `fetch` mínimo ao service worker: navegação network-first com fallback, assets do mesmo escopo network-first com fallback do cache, e **bloqueio explícito de `/api/`** (nunca cachear preço, disponibilidade, status ou PII) | `../frontend/public/sw.js` | Teste unitário do SW com `service-worker-mock` ou teste de contrato por leitura; E2E garantindo que `/api` não é servido do cache |
| A2 | Completar o manifest com `id: "/"`, `orientation`, `categories` e `screenshots` (quando houver imagens reais) | `../frontend/public/manifest.webmanifest` | `make icons-check` continua passando |
| A3 | Adicionar metas `apple-mobile-web-app-capable`, `apple-mobile-web-app-status-bar-style`, `apple-mobile-web-app-title` e `theme-color` | `../frontend/index.html` | Inspeção em iOS; teste de E2E lendo o `<head>` |
| A4 | Gerar ícone 180×180 a partir do logo e apontar `apple-touch-icon` para ele | `../frontend/public/icons/`, `../frontend/index.html`, `../scripts/generate_icons.py`, `../scripts/check_pwa_icons.py` | `make icons` e `make icons-check`; `unittest` do gerador e do validador |
| A5 | Revisar CSP para o handler de `fetch` não quebrar (`connect-src` já cobre `'self'`) | `../frontend/csp.ts`, `../frontend/nginx.conf` | `make config-check`, `make sentry-check`, `make analytics-check` |
| A6 | Verificar instalabilidade em Chrome Android, Safari iOS, Chrome desktop e Edge | — | Checklist da seção 4 preenchido no PR |

**Aceite da Fase A:** Chrome Android e Chrome desktop oferecem instalação; iOS instala pela Tela de Início com ícone correto; nenhuma chamada `/api` é cacheada; push continua funcionando.

### Fase B — Instalação dentro do app (P1)

Objetivo: tornar a instalação descobrível sem depender do menu do navegador.

| ID | Tarefa | Arquivos | Teste |
|---|---|---|---|
| B1 | Criar `usePwaInstall`: captura `beforeinstallprompt`, expõe `canInstall`, `isInstalled` (`display-mode: standalone` e `navigator.standalone`), `promptInstall()` e `dismiss()` | `../frontend/src/composables/usePwaInstall.ts` | `usePwaInstall.test.ts` (evento, standalone, dismiss, iOS) |
| B2 | Persistir o "dispensar" em storage versionado, no padrão de `../frontend/src/features/orders/orderAccessToken.ts`; nunca acessar `localStorage` direto no componente | `../frontend/src/features/pwa/installDismissal.ts` | Teste de leitura/escrita e versão do schema |
| B3 | Criar `InstallPrompt` com CTA "Instalar app" e "Agora não", variante iOS com passo a passo (Compartilhar → Adicionar à Tela de Início) e estado "já instalado" oculto | `../frontend/src/components/InstallPrompt.vue` | `InstallPrompt.test.ts` (Android, iOS, instalado, dispensado) |
| B4 | Exibir o convite na home (abaixo da `CartSummaryBar`) e em `/meus-pedidos`; não exibir em checkout, produto ou tracking para não competir com o pedido | `../frontend/src/views/HomeView.vue`, `../frontend/src/views/MyOrdersView.vue` | Testes das views |
| B5 | Garantir acessibilidade: `aria-live`, foco visível, alvo de 44 px, contraste AA, respeito a `prefers-reduced-motion` e apenas tokens do design system | `../frontend/src/components/InstallPrompt.vue` | `axe-core` no E2E; `make design-check` |
| B6 | Registrar a decisão em `13-decisoes-e-pendencias.md` e atualizar `07-design-system-e-experiencia.md` e `../AGENTS.md` | `../docs/` e `../AGENTS.md` | `make docs-check` |

**Aceite da Fase B:** em Chrome Android aparece o convite, o clique abre o prompt nativo e a dispensa não volta na mesma versão; em iOS aparece o passo a passo; com o app já instalado, o convite não é renderizado; acessibilidade e design system validados.

### Fase C — Offline e atualização (P2, opcional)

Só executar se abrir o app sem rede for requisito de produto. Hoje o pedido sempre depende do servidor.

| ID | Tarefa | Arquivos | Teste |
|---|---|---|---|
| C1 | Precache do app shell (HTML, JS/CSS com hash, ícones, fontes) com nome de cache versionado | `../frontend/public/sw.js` | E2E offline carregando a home |
| C2 | Estratégia: network-first para navegação com fallback para `index.html`; cache-first para assets estáticos; `/api` sempre network | `../frontend/public/sw.js` | Teste de que `/api` não vem do cache |
| C3 | Aviso "Nova versão disponível" com `controllerchange` e recarregamento controlado | `../frontend/src/components/` e `../frontend/public/sw.js` | Teste unitário do aviso |
| C4 | Limpeza de caches antigos na ativação | `../frontend/public/sw.js` | Teste de ativação com cache legado |

**Aceite da Fase C:** home, cardápio e páginas estáticas abrem sem rede; dados de pedido, preço e status nunca vêm do cache; atualização de versão é avisada.

### Fase D — Testes, documentação e gate

| ID | Tarefa | Arquivos |
|---|---|---|
| D1 | E2E `pwa.spec.ts`: manifest servido com MIME correto, SW registrado, prompt/dismiss, `display-mode` standalone simulado | `../frontend/e2e/pwa.spec.ts` |
| D2 | Testes dos scripts Python de ícones e do novo ícone 180 | `../scripts/test_generate_icons.py`, `../scripts/test_check_pwa_icons.py` |
| D3 | Atualizar `06-contrato-api.md` §17, `07-design-system-e-experiencia.md`, `13-decisoes-e-pendencias.md`, `../AGENTS.md` e `../README.md` | `../docs/` e raiz |
| D4 | Rodar o gate completo | `make fmt`, `make lint`, `make test`, `make docs-check`, `make design-check`, `make config-check`, `make sentry-check`, `make analytics-check`, `make icons-check` |

**Aceite da Fase D:** todos os comandos acima passam; o PR traz evidência de instalação em Android, iOS e desktop.

---

## 6. Regras que a implementação não pode violar

- O service worker **nunca** cacheia `/api/`: preço, taxa, disponibilidade, status e dados pessoais vêm sempre do servidor.
- Push continua opt-in e com payload mínimo, sem PII (D-064).
- O convite de instalação não bloqueia checkout, produto nem acompanhamento de pedido.
- Nenhuma cor, fonte, espaçamento ou componente novo fora de `../design-system/tokens.css` e `../design-system/README.md`.
- A dispensa do convite é local, versionada e reversível ao limpar dados do navegador; não vira dado no servidor.
- Nenhum código novo sem teste correspondente (`../AGENTS.md` §2 e §11).

---

## 7. Riscos

| Risco | Mitigação |
|---|---|
| Critérios de instalabilidade mudam entre versões de navegador | Fase A e D incluem verificação manual no navegador-alvo; não depender só de teste automatizado |
| iOS não dispara `beforeinstallprompt` | Fase B entrega instrução manual específica; não prometer prompt nativo no iPhone |
| Service worker sem cache deixa o app instalado inutilizável sem rede | Decidir explicitamente sobre a Fase C antes de comunicar suporte offline |
| Push no iOS exige instalação e permissão | Texto do `PushOptIn` deve indicar a dependência quando não instalado |
| `sw.js` com `no-store` pode atrasar atualização do app | Fase C adiciona aviso de nova versão e limpeza de cache |
| CSP e nonce do GTM interagem com o SW | Fase A5 valida `config-check`, `sentry-check` e `analytics-check` |

---

## 8. Decisões pendentes

1. **Escopo:** apenas documentar a instalação manual ou executar as Fases A e B?
2. **Offline:** abrir sem rede é requisito? Se não, a Fase C fica fora e o suporte offline não é prometido.
3. **Pontos de exibição do convite:** home e `/meus-pedidos` (proposta) ou também `/contato` e `/privacidade`?
4. **Screenshots do manifest:** depende de imagens reais das telas; não usar captura do protótipo como se fosse produto.

Recomendação: executar Fase A + B e adiar a Fase C, porque o produto depende de dados sempre atuais do servidor.

---

## 9. Definição de pronto deste planejamento

- [ ] Fases aprovadas e escopo (A, B, C) definido.
- [ ] Decisão registrada em `13-decisoes-e-pendencias.md`.
- [ ] Tarefas da fase aprovada abertas no backlog com critério de aceite.
- [ ] Responsável e prazo definidos.

---

## 10. Referências

- `../AGENTS.md` — regras de engenharia, design system e gate de commit.
- `13-decisoes-e-pendencias.md` — D-064 e decisões seguintes.
- `06-contrato-api.md` §17 — endpoints de push.
- `07-design-system-e-experiencia.md` — componentes, acessibilidade e tokens.
- `../design-system/README.md` — regra visual e ícones do PWA.
- `../frontend/public/manifest.webmanifest` — manifest atual.
- `../frontend/public/sw.js` — service worker atual.
- `../frontend/src/services/push.ts` — registro do SW e inscrição push.
