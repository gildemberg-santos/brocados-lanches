# Brocados Lanches — Projeto

**Status:** Fases 1 a 4 entregues no código: CI, seed, E2E do fluxo principal e de cenários críticos de falha, catálogo, personalização, carrinho, cotação server-side, checkout, pedido persistido, handoff WhatsApp e painel com catálogo, loja, pedidos, usuários e auditoria. O Épico 8 entregou páginas institucionais/legais provisórias, SEO básico (JSON-LD e `robots.txt`), fontes self-hosted, imagens WebP/AVIF, status da loja na home e correções de acessibilidade no checkout. Faltam textos legais aprovados, domínio para sitemap/canonical, injeção de falha de handoff no E2E e infra de lançamento; catálogo e taxas dependem de validação do cliente.  
**Data de entrada:** 18/11/2026  
**Origem:** `~/Downloads/brocados_lanches_design_system_responsive_prototype_studio.html`  
**Classificação:** material de cliente — uso interno.

---

## 1. Objetivo

Reunir a presença digital de pedidos da Brocados Lanches:

- o protótipo e o design system recebidos;
- o esqueleto de produção em Go, Vue e MongoDB;
- a documentação completa de produto, arquitetura, dados, API, design, backlog, testes e operação;
- o snapshot funcional do site público `https://cardpiobrocadoslanchess.ola.click/` como referência validável;
- o inventário do que já está pronto e do que ainda é simulação;
- o briefing e as pendências para a V1.

O arquivo `design-system/brocados-lanches-design-system-v2.5.html` é uma **referência visual e funcional**, não a base do produto. Ele não tem backend, persistência, autenticação nem pagamento. O site público da OlaClick é referência funcional e de conteúdo, não fonte visual nem importação automática.

**Stack:** Go + Chi (backend), Vue 3 + Vite + TypeScript + Pinia (frontend), MongoDB 8+ e Docker Compose para o ambiente integrado. As regras de arquitetura, testes e commit estão em `AGENTS.md`.

---

## 2. O que já existe

### Protótipo de design

O arquivo `design-system/brocados-lanches-design-system-v2.5.html` documenta a identidade visual e as telas de referência:

| Bloco | Conteúdo |
|---|---|
| Design System | Identidade e paleta, escala tipográfica, botões, cards, inputs, responsividade e componentes admin |
| Protótipo do cliente | Home, Cardápio, Personalizar, Carrinho, Checkout e Créditos |
| Painel administrativo | Dashboard, Produtos, Categorias, Locais e Taxas, Conta e Contato |
| Responsividade | Mobile em 375 px e desktop em 1280 px |
| Dados de demonstração | Categorias, produtos e pedidos fictícios em `design-system/seed.json`; loja segue `/contato` e zonas/taxas foram fornecidas para desenvolvimento |

### Esqueleto de produção

O esqueleto da Fase 1 já inclui:

- API Go + Chi com `/healthz`, `/readyz` e raiz versionada em `/api/v1`;
- conexão com MongoDB e verificação real no readiness;
- domínio e repositórios de catálogo com validação, índices idempotentes e testes de integração com MongoDB real;
- API pública de catálogo com `GET /api/v1/menu` e `GET /api/v1/delivery-zones`, filtros de ativos/disponibilidade e testes de service e handler;
- cotação server-side em `POST /api/v1/orders/quote`, sem persistência, com validação de itens/opções/adicionais/zona/status da loja e cálculo centralizado em `domain.BuildQuote`;
- criação de pedido em `POST /api/v1/orders`, com idempotência, snapshot congelado, número sequencial, `publicId` opaco, link `wa.me` gerado após a persistência e token opaco de histórico devolvido ao navegador;
- acompanhamento público em `GET /api/v1/orders/{publicId}`, sem telefone, endereço, observação ou `whatsappUrl`, com sinais de mudança em `WS /api/v1/orders/{publicId}/events`;
- histórico do cliente em `GET /api/v1/orders/history`, paginado e autenticado por token no cabeçalho `Authorization`, sem login nem consulta por telefone, com a tela `/meus-pedidos`;
- fila e detalhe administrativos acompanham criações e transições por `WS /api/v1/admin/orders/events`, com sessão e eventos sem PII;
- autenticação administrativa em `/api/v1/admin/auth`: login/logout/me com Argon2id, sessão opaca hasheada em cookie `HttpOnly`, rotação, expiração ociosa/absoluta, CSRF por origem e rate limit de login; bootstrap do primeiro `owner` por `ADMIN_BOOTSTRAP_*`;
- shell e guard do painel em `/admin`: login, rotas lazy, `me` no servidor, menu por papel (`owner`/`operator`), redirecionamento `401` para login e tela `403`; o proxy de desenvolvimento alinha `Origin`/`Host` à API;
- API administrativa de catálogo em `/api/v1/admin`: `GET/POST/PATCH` de categorias, produtos, adicionais e zonas com paginação, filtros, allowlist de ordenação, validação, autorização por papel, CSRF e auditoria;
- configuração da loja em `GET/PATCH /api/v1/admin/store`: kill switch, horários e contato validados no servidor, com auditoria sem dados pessoais;
- API administrativa de pedidos em `/api/v1/admin/orders`: fila com cliente, contato, itens e valores, detalhe completo e transições com `409`, `statusHistory` e auditoria;
- fila e detalhe no painel em `/admin/pedidos`: busca, filtros, paginação, histórico e ações contextuais de status com confirmação de cancelamento;
- telas administrativas de catálogo em `/admin/produtos`, `/admin/categorias`, `/admin/adicionais` e `/admin/locais`: listagem com busca, filtro por situação e paginação, formulários com slug, preço em reais convertido para centavos, ordem, disponibilidade, grupos de opções e adicionais vinculados;
- configuração da loja em `/admin/loja`: kill switch, contato, prazo e horários por dia da semana com intervalos e validação no cliente antes do PATCH;
- servidor HTTP com timeouts, logs JSON sem PII e shutdown gracioso;
- monitoramento de erros com Sentry somente para `5xx`, panics e timeout, com sanitização antes do envio, DSN por ambiente e nenhum dado do pedido, tracing ou source map (D-047);
- frontend Vue 3 com Vite, TypeScript strict, Pinia, Vue Router e Tailwind compilado;
- home, cardápio com busca e filtro por categoria, detalhe de produto e personalização com grupos de opções, adicionais, observação e total estimado;
- carrinho persistente com schema versionado, validação contra o catálogo, quantidade, remoção, limpeza, estado vazio e subtotal sem taxa; a taxa e o total aparecem no checkout, após a escolha de entrega/retirada e zona;
- checkout com entrega/retirada, zona, endereço, pagamento, troco e validação por campo; preferências de entrega, contato, endereço e pagamento salvas no navegador após o pedido, sem observação nem troco, com opção de apagar em `/privacidade`; token de histórico guardado no navegador e reenviado no próximo pedido; confirmação que limpa o carrinho somente após `201` e permite reenviar/copiar o link do WhatsApp;
- estados de carregando, vazio, erro, esgotado e sucesso nas telas do catálogo, carrinho, checkout e pedido;
- componentes reutilizáveis (`BaseButton`, `ProductCard`, `OptionGroup`, `AddonRow`, `PriceText`, `AdminOrderFilters`, `OrderStatusBadge`, `OrderStatusActions`, `AdminCatalogFilters`, `AdminCatalogForm`, `AdminCatalogList`, `AdminProductForm` e outros) e services/stores tipados;
- tokens do design system importados diretamente de `design-system/tokens.css`;
- testes de backend com `testing`/`httptest` e teste de integração opcional com MongoDB real;
- testes de frontend com Vitest + Vue Test Utils;
- seed de desenvolvimento e teste a partir de `design-system/seed.json`, com valores em centavos e marcação de dado fictício;
- harness E2E com Playwright: smoke da home, navegação para o cardápio, acesso anônimo/credenciais inválidas ao painel, pedido → fila → detalhe → mudança de status, propagação da mudança para o acompanhamento por WebSocket e cenários críticos de falha (loja fechada, esgotado, zona inativa, retirada, troco, idempotência, transição inválida e logout) em desktop e mobile, com API isolada em `brocados_test`, seed fictício aplicado pelo `make test-e2e`, um worker por vez e contas administrativas separadas para respeitar os rate limits;
- CI no GitHub Actions com jobs de documentação/design, backend, frontend e E2E;
- Dockerfiles de API e web, Nginx same-origin e `compose.yaml` com MongoDB;
- validação de documentação, design system, proxies de tempo real e integração do Sentry no gate de commit.

### Planejamento da V1

A documentação completa está em `docs/README.md`:

- `docs/03-prd.md` — escopo, personas, requisitos e critérios de lançamento;
- `docs/04-arquitetura.md` — camadas, fluxos, segurança e deploy;
- `docs/05-modelo-de-dados.md` — coleções, campos, índices e retenção;
- `docs/06-contrato-api.md` — endpoints, erros e idempotência;
- `docs/07-design-system-e-experiencia.md` — tokens, componentes, telas e acessibilidade;
- `docs/08-backlog.md` — épicos, histórias, tarefas e aceite;
- `docs/09-qualidade-e-testes.md` — matriz de testes e gates;
- `docs/10-operacao-e-lancamento.md` — ambientes, backup, monitoramento e LGPD;
- `docs/11-roadmap.md` — fases, marcos e caminho crítico;
- `docs/12-referencia-ola-click.md` — snapshot do site público;
- `docs/13-decisoes-e-pendencias.md` — decisões e perguntas abertas.

> **Atenção:** telefone, endereço, preços e taxas do seed são **placeholders**. O snapshot do site público também precisa de validação. Nada entra em produção sem confirmação do cliente.

---

## 3. Estrutura

```text
brocados-lanches/
├── AGENTS.md
├── README.md
├── Makefile
├── compose.yaml
├── compose.offline.yaml
├── .dockerignore
├── .env.example
├── backend/
│   ├── cmd/api/              # composição, configuração e shutdown
│   ├── internal/
│   │   ├── config/           # ambiente e validação
│   │   ├── httpapi/          # router, handlers e middleware
│   │   ├── repository/       # conexão MongoDB e repositórios de catálogo
│   │   ├── domain/           # entidades, enums e erros de domínio
│   │   ├── service/          # regras de negócio e casos de uso
│   │   └── platform/         # clock, IDs, log e integrações
│   ├── scripts/seed/         # seed de desenvolvimento e teste
│   ├── vendor/               # dependências Go versionadas para build offline
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── router/
│   │   ├── services/         # cliente HTTP e endpoints
│   │   ├── stores/           # Pinia
│   │   ├── views/
│   │   └── styles/           # Tailwind e import dos tokens
│   ├── e2e/                  # Playwright (smoke da base)
│   ├── Dockerfile
│   ├── Dockerfile.runtime
│   ├── nginx.conf
│   ├── index.html
│   ├── package.json
│   ├── playwright.config.ts
│   ├── pnpm-lock.yaml
│   ├── vite.config.ts
│   └── tsconfig.json
├── scripts/                  # validadores de documentação e design system
├── .github/workflows/ci.yml  # CI
├── .githooks/pre-commit
├── design-system/
├── docs/
├── briefing/
├── assets/
└── referencias/
```

**Nomes:** pastas em `kebab-case`; componentes Vue em `PascalCase.vue`; stores `useXStore.ts`; composables `useX.ts`; arquivos Go em `snake_case.go`.

---

## 4. Como rodar

### Pré-requisitos

| Ferramenta | Versão mínima |
|---|---|
| Go | 1.27 |
| Node.js | 22.12 |
| pnpm | 10.2 |
| Docker + Compose | Docker 29 / Compose v2.20+ |

Quem usa asdf pode adotar as versões fixadas em `.tool-versions` (Node 22.23.5). Para o lint completo do backend, instale o `golangci-lint` v2 (`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0`); sem ele, `make lint` cai para `go vet`.

### Com Docker Compose

```bash
cp .env.example .env
make up
```

O `make up` constrói as imagens, sobe MongoDB, API e web, e espera os health checks. Depois:

| Serviço | URL |
|---|---|
| Aplicação web | http://localhost:8081 |
| API | http://localhost:8080 |
| Liveness | http://localhost:8080/healthz |
| Readiness | http://localhost:8080/readyz |
| Readiness via web | http://localhost:8081/readyz |
| MongoDB | `localhost:27017` |

Para criar o primeiro usuário `owner` no ambiente integrado, defina as três variáveis `ADMIN_BOOTSTRAP_NAME`, `ADMIN_BOOTSTRAP_EMAIL` e `ADMIN_BOOTSTRAP_PASSWORD` no `.env` antes do primeiro `make up` (ou recrie a API depois de defini-las). O Compose repassa essas variáveis e o bootstrap só cria o usuário quando `admin_users` está vazio. Remova-as do `.env` após o primeiro acesso.

Comandos úteis:

```bash
make logs     # acompanha os logs
make ps       # mostra o estado dos containers
make down     # derruba os containers sem apagar o volume do MongoDB
```

O backend é construído com as dependências de `backend/vendor/`, sem acesso à rede. O frontend baixa as dependências do npm no build da imagem; o primeiro build precisa de acesso ao registry. Os Dockerfiles que compilam o frontend (`Dockerfile` e `frontend/Dockerfile`) copiam `design-system/tokens.css` e `design-system/tokens.json`: o QR do Pix importa o JSON e `vue-tsc` falha se ele faltar no contexto. `make design-check` valida as duas cópias.

Se o Docker não conseguir acessar o registry npm, use o caminho offline:

```bash
make up-offline
```

Ele compila o frontend no host (`make build-web`) e monta a imagem web com `frontend/Dockerfile.runtime` e `compose.offline.yaml`, sem instalar pacotes npm dentro do Docker.

### Proposta de deploy no Render (pendente de decisão)

A proposta de deploy usa **um único container** (estratégia do `restaurante-canto-verde`): o `Dockerfile` raiz compila a API Go (`backend/vendor`), compila a SPA Vue e monta um runtime com nginx + Go. O nginx escuta `PORT` do Render, serve `frontend/dist`, faz proxy de `/api/`, `/healthz` e `/readyz` para a API local em `API_PORT=3000` e preserva `X-Forwarded-Proto` para o CSRF.

O `render.yaml` define um único web service `brocados-lanches` com `dockerfilePath: ./Dockerfile`, health check `/healthz` e plano `free` (cold start após inatividade).

Se a proposta for aprovada, use **Render > New > Blueprint**, selecione a branch que contém o `render.yaml` e informe `MONGODB_URI` (MongoDB Atlas, com usuário e senha embutidos na URI), `ORDER_ACCESS_SECRET` (ao menos 32 caracteres), `ADMIN_BOOTSTRAP_NAME`, `ADMIN_BOOTSTRAP_EMAIL` e `ADMIN_BOOTSTRAP_PASSWORD`. O blueprint define `MONGO_DB=brocados` e `API_PORT=3000`; ajuste `MONGO_DB` se o banco do Atlas tiver outro nome. `MONGODB_USERNAME` e `MONGODB_PASSWORD` não são lidos pelo app quando a URI já contém as credenciais.

O MongoDB Atlas precisa aceitar a conexão do Render (allowlist `0.0.0.0/0` se não houver IP fixo, ou PrivateLink). Após o primeiro deploy e a criação do `owner`, remova `ADMIN_BOOTSTRAP_*` do Render.

### Desenvolvimento local

Com um MongoDB disponível em `localhost:27017`:

```bash
cp .env.example .env
make setup
make dev
```

- API: `http://localhost:8080`
- Frontend com Vite: `http://localhost:5173`
- O Vite faz proxy de `/api`, `/healthz` e `/readyz` para a API.
- Para subir apenas o MongoDB via Docker: `docker compose up -d mongo`.
- `make dev-api` usa Air (hot reload): alterar arquivos `.go` em `backend/cmd` ou `backend/internal` reconstrói e reinicia a API automaticamente. Se o Air não estiver instalado, instale com `go install github.com/air-verse/air@v1.67.4`.

Também é possível rodar os lados separadamente:

```bash
make dev-api
make dev-web
```

#### Acesso por túnel (ngrok)

Para abrir o desenvolvimento fora da máquina, aponte o túnel para o Vite na porta 5173:

```bash
ngrok http 5173
```

O host `overhelpful-readily-lynell.ngrok-free.dev` está liberado em `server.allowedHosts` de `frontend/vite.config.ts`. A aplicação funciona por esse domínio como no `localhost`: as rotas `/api`, `/healthz` e `/readyz` continuam passando pelo proxy do Vite para a API, os canais WebSocket seguem com `ws: true`, o CSP usa `'self'` no domínio do túnel e o proxy alinha `Origin`/`Host` para o CSRF administrativo. A sessão do painel usa o mesmo cookie `SameSite=Lax`, sem `Secure` em desenvolvimento; o túnel serve HTTPS, então o navegador a envia normalmente.

A liberação é apenas uma allowlist explícita — não use `allowedHosts: true`. Se o domínio do túnel mudar, atualize `frontend/vite.config.ts`, `scripts/check_realtime_proxy.py` e o teste correspondente, e rode `make config-check`. Essa configuração é somente de desenvolvimento; em produção o nginx serve a SPA com `server_name _`, repassa `X-Forwarded-Proto` ao proxy de `/api/` e não depende dessa allowlist — o domínio público é definido no DNS/proxy da plataforma.

### Variáveis de ambiente

`cp .env.example .env` cria a configuração local. O arquivo `.env` não é versionado e é carregado automaticamente pelo `Makefile`.

| Variável | Padrão | Uso |
|---|---|---|
| `APP_ENV` | `development` | `development`, `test` ou `production` |
| `PORT` | `8080` | Porta interna da API |
| `MONGO_URI` | `mongodb://localhost:27017` | Conexão usada fora do Compose; `MONGODB_URI` é aceito como alias |
| `MONGO_DB` | `brocados_dev` | Banco da API |
| `ADMIN_BASE_URL` | `http://localhost:5173` em dev; vazio em prod | Base do link do pedido enviado no webhook; em produção exige HTTPS |
| `ORDER_ACCESS_SECRET` | valor fictício apenas em dev | Segredo HMAC para tokens de histórico; obrigatório com pelo menos 32 caracteres em produção |
| `API_PORT` | `8080` | Porta publicada da API |
| `WEB_PORT` | `8081` | Porta publicada da web |
| `MONGO_PORT` | `27017` | Porta publicada do MongoDB |

### Dados de desenvolvimento

Os dados de `design-system/seed.json` servem apenas para desenvolvimento e teste. As 5 categorias, os 37 produtos, preços, disponibilidade, descrições e imagens foram copiados do catálogo público em `https://cardpiobrocadoslanchess.ola.click/products` em 23/11/2026. Contato, tempo de entrega e horários da loja passaram a seguir o status publicado em `/contato` em 25/11/2026; as 30 zonas e taxas foram fornecidas para o desenvolvimento, e os pedidos continuam fictícios. Nada do seed foi validado pelo cliente para produção.

```bash
make seed         # aplica em brocados_dev
make seed-reset   # esvazia categorias, produtos, zonas e loja, e reaplica
make seed-check   # valida o JSON sem conectar no MongoDB
```

- Reais são convertidos para centavos em Go, sem ponto flutuante (`49.99` → `4999`).
- As imagens originais (800 px, PNG/JPEG) e as variantes geradas WebP/AVIF ficam em `frontend/public/products/`, com nomes derivados do slug do produto. `ProductImage` usa `<picture>` com AVIF/WebP e mantém o arquivo original como fallback; o validador de design system exige as três versões para cada imagem do seed.
- Cada documento recebe `seed.fictitious: true` e `seed.source: "design-system/seed.json"`. O marcador identifica documento criado pelo seed de desenvolvimento; não afirma que todos os campos sejam inventados.
- Para popular a home, três produtos disponíveis do catálogo são marcados como `featured`: Combo 3 hambúrguer, BURGER FRESCURINHA e Batata G. A escolha é apenas uma amostra de desenvolvimento, não um ranking real de pedidos.
- O comando recusa `APP_ENV=production`, o banco `brocados` e nomes sem sufixo `_dev` ou `_test`.
- O reset não toca em usuários, sessões, pedidos nem auditoria.
- Nenhum usuário admin é criado pelo seed.

> Nunca rode seed ou testes contra um banco de produção. Use `brocados_dev` ou `brocados_test`.

### Migração versionada de dados de referência

A migração `20261125-dados-referencia` reaproveita o plano determinístico do seed para atualizar `store_settings`, categorias, produtos e zonas. Ela não apaga documentos: os itens que não estão no plano são desativados (`active: false`; produtos também `available: false`). Pedidos, usuários, sessões e auditoria não são tocados.

```bash
make migrate-reference-check  # valida o plano sem conectar no MongoDB

# Produção: a URI e a confirmação vêm do ambiente, nunca do repositório.
APP_ENV=production MONGO_DB=brocados \
  MIGRATION_CONFIRM=APPLY_VALIDATED_REFERENCE_DATA_20261125 \
  make migrate-reference
```

- Sem `-apply`, o comando apenas valida o plano; `make migrate-reference` já envia a flag.
- `APP_ENV=production` exige `MONGO_DB=brocados` e a confirmação acima; não existe atalho para gravar em produção.
- Os documentos escritos recebem `migration: { version: "20261125-dados-referencia", source: "design-system/seed.json" }`, distinto do marcador `seed.fictitious`.
- Em produção, o kill switch `isOpen` atual é preservado: a migração não altera essa decisão da operação. Em dev/teste o valor do seed é mantido para o E2E.
- **Não execute em produção sem validar antes** catálogo, preços, horários, contato, zonas e taxas com a loja. O seed é referência de desenvolvimento, não conteúdo aprovado.
- Rollback: restaurar o backup anterior das quatro coleções ou aplicar uma migração corretiva versionada; itens desativados podem ser reativados com registro.

Nunca armazene a URI de produção em arquivos versionados. Use variável de ambiente injetada pelo secret manager da plataforma.

---

## 5. Testes e validação

```bash
make fmt          # gofmt + Prettier
make fmt-check    # verifica formatação sem alterar arquivos
make lint         # go vet/golangci-lint + ESLint + vue-tsc
make test         # docs, design, proxies, Sentry, ícones do PWA, seed, Go e Vitest
make docs-check   # links relativos da documentação
make design-check # tokens, cores literais e CDNs no frontend
make config-check # upgrade WebSocket no Vite e no nginx
make sentry-check # DSN, PII, escopo de erros e CSP do Sentry
make icons-check  # ícones do PWA, manifest e logo em SVG
make icons        # regera os ícones do PWA a partir do logo (exige ImageMagick)
make build        # binário Go em backend/bin/api e dist do frontend
```

Os ícones do PWA em `frontend/public/icons/` são artefatos versionados gerados a partir de `frontend/public/icons/logo.svg` (o mesmo desenho do `BrandLogo`). `make icons` rasteriza o SVG com ImageMagick e `make icons-check` valida tamanho, opacidade, antialiasing, cor de fundo e a zona segura do ícone maskable; `make test` roda o segundo.

O teste de integração do repositório e o seed usam um MongoDB real:

```bash
cd backend && MONGO_TEST_URI=mongodb://localhost:27017 \
  go test -race ./internal/seed ./internal/repository -v

MONGO_URI=mongodb://localhost:27017 MONGO_DB=brocados_test make seed
```

O E2E usa Playwright, sobe a API com `brocados_test` e não faz parte de `make test`:

```bash
cd frontend && pnpm exec playwright install chromium
docker compose up -d mongo
make test-e2e
```

- `make test-e2e` sobe Vite e a API nas portas 5173 e 8080.
- Se a API já estiver rodando em 8080, pare antes: o servidor do E2E não é reaproveitado para não usar o banco de desenvolvimento.
- Para apontar para outro MongoDB, defina `MONGO_URI` (ou `MONGODB_URI`) e `MONGO_DB` no ambiente.

### CI

O workflow `.github/workflows/ci.yml` roda em pull request, push para `main` e execução manual, com quatro jobs:

| Job | Verifica |
|---|---|
| Documentação, design e configuração | `docs-check`, `design-check`, `config-check`, `sentry-check`, `analytics-check`, `icons-check` e testes dos validadores |
| Backend | `gofmt`, `go vet`, `go test -race` com MongoDB 8, seed e build |
| Frontend | Prettier, ESLint, `vue-tsc`, Vitest e build |
| E2E | Chromium + Playwright com MongoDB 8 como serviço |

O pipeline não usa secrets: as versões vêm de `backend/go.mod`, `frontend/package.json` e `frontend/pnpm-lock.yaml`. O relatório do Playwright fica como artefato quando o job E2E falha.

O gate de commit executa `make lint`, `make test`, `make docs-check`, `make design-check`, `make config-check`, `make sentry-check` e `make icons-check`. Ative o hook uma vez por clone:

```bash
git config core.hooksPath .githooks
```

Se alguma verificação não puder ser executada, registre no PR o que ficou sem validação.

---

## 6. Limites do protótipo e do esqueleto

O protótipo **não** entrega:

- persistência: recarregar a página zera carrinho, produtos e configurações;
- pedido real: o botão de WhatsApp apenas simula o envio;
- backend, banco, autenticação ou controle de acesso;
- pagamento;
- imagens reais dos produtos;
- SEO, acessibilidade auditada ou política de privacidade;
- Tailwind compilado: o protótipo usa CDN e precisa de internet.

O esqueleto **entrega** rate limits do contrato, concorrência/idempotência com teste, E2E do fluxo de compra e do acesso por papel (ver `.github/workflows/ci.yml`). Ainda **não** entrega:

- textos definitivos de privacidade, termos e créditos aprovados pelo cliente/jurídico;
- domínio para `sitemap.xml` e URL canônica (o `robots.txt` e o JSON-LD já existem);
- contadores de rate limit compartilhados entre réplicas e atomicidade garantida em MongoDB standalone;
- injeção de falha de handoff/retry no E2E, troco inválido e duplo clique no envio;
- telas de relatórios e impressão/KDS;
- deploy de produção, backup e monitoramento.

Esses pontos estão priorizados em `docs/08-backlog.md` e `docs/11-roadmap.md`. O site público de referência está analisado em `docs/12-referencia-ola-click.md`.

---

## 7. Próximos passos

1. Fechar o Épico 0: confirmar catálogo, taxas, horários, contatos, pagamentos, fotos e textos legais.
2. Aprovar os textos institucionais/legais e definir domínio para sitemap/canonical, além de executar auditoria de acessibilidade com axe (Épico 8).
3. Injetar falha de handoff/retry e cobrir troco inválido e duplo clique no E2E (Épicos 4 e 9).
4. Endurecer rate limit distribuído e atomicidade em MongoDB standalone (Épicos 9 e 10).
5. Decidir hospedagem, configurar deploy, backup, monitoramento e go-live (Épico 10).

---

## 8. Documentos relacionados

- `AGENTS.md` — regras de arquitetura, testes, commit e operação.
- `briefing/chamado.md` — escopo, pendências e dados a confirmar.
- `docs/README.md` — índice da documentação.
- `docs/01-inventario-prototipo.md` — inventário funcional e técnico do HTML.
- `docs/02-plano-de-producao.md` — plano histórico da Fase 1.
- `docs/03-prd.md` — PRD da V1.
- `docs/04-arquitetura.md` — arquitetura técnica.
- `docs/05-modelo-de-dados.md` — modelo MongoDB.
- `docs/06-contrato-api.md` — contrato HTTP.
- `docs/07-design-system-e-experiencia.md` — design system e UX.
- `docs/08-backlog.md` — backlog executável.
- `docs/09-qualidade-e-testes.md` — qualidade e testes.
- `docs/10-operacao-e-lancamento.md` — operação e go-live.
- `docs/11-roadmap.md` — roadmap.
- `docs/12-referencia-ola-click.md` — análise do site público.
- `docs/13-decisoes-e-pendencias.md` — decisões e pendências.
- `design-system/README.md` — regra visual e validação obrigatória.
- `design-system/tokens.css` — fonte dos tokens de marca.
- `design-system/tokens.json` — os mesmos tokens para ferramentas.
- `design-system/seed.json` — dados fictícios para desenvolvimento.
- `design-system/brocados-lanches-design-system-v2.5.html` — protótipo visual; somente leitura.
- `compose.yaml` — MongoDB, API e web no ambiente integrado.
