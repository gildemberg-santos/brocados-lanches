# Backlog — Brocados Lanches V1

**Versão:** 1.3  
**Atualizado em:** 10/12/2026  
**Status:** Épico 1 em andamento (CI, seed e harness E2E entregues; preview por PR pendente); Épico 2 com US-020, US-021, US-023, US-024 e US-025 concluídas; Épico 3 com US-030 a US-034 concluídas; Épico 4 com US-040 a US-043 concluídas; Épico 6 com US-060 a US-067 concluídas (API e painel); Épico 7 com US-070 a US-074 concluídas (API e painel); Épico 8 parcial (rotas institucionais/legais com texto provisório, SEO básico, mídia otimizada e ajustes de acessibilidade entregues; textos aprovados, axe, sitemap e canonical entregues; textos aprovados e axe pendentes); Épico 12 com US-123, US-120, US-121 e US-122 concluídas a partir da auditoria de conformidade visual; Épico 14 com US-140 a US-143 concluídas em 28/11/2026; Épico 15 com US-144 implementada em 28/11/2026; Épico 16 (instalação do PWA) planejado em 10/12/2026 com US-150 a US-158, sem história iniciada.

**Relacionados:** `03-prd.md`, `04-arquitetura.md`, `05-modelo-de-dados.md`, `06-contrato-api.md`, `07-design-system-e-experiencia.md`, `09-qualidade-e-testes.md`, `11-roadmap.md`, `13-decisoes-e-pendencias.md`, `14-auditoria-design-system.md`, `15-planejamento-instalacao-pwa.md`.

---

## 1. Como usar

- Cada épico tem objetivo, histórias e tarefas técnicas.
- Histórias têm prioridade, tamanho, dependências e critérios de aceite.
- Tarefas técnicas são um checklist de implementação; não substituem os critérios de aceite.
- Um item só entra em “pronto para desenvolvimento” quando o Épico 0 estiver resolvido para o assunto.
- Toda história de código nasce com teste; toda mudança de contrato atualiza `06-contrato-api.md`.
- Não misture refatoração ampla com funcionalidade.

### 1.1 Prioridades

| Código | Significado |
|---|---|
| P0 | Bloqueia lançamento ou segurança |
| P1 | Necessário para V1 de qualidade, mas não impede piloto controlado |
| P2 | Pós-lançamento |

### 1.2 Tamanhos

| Código | Esforço relativo | Regra |
|---|---|---|
| P | Até 2 dias | Pequeno e isolado |
| M | 3–5 dias | Uma área, poucos arquivos |
| G | 6–10 dias | Múltiplas camadas ou tela completa |
| GG | > 10 dias | Deve ser dividido antes de iniciar |

Tamanhos são relativos e não comprometem prazo. Ver `11-roadmap.md`.

### 1.3 Status

`Planejado`, `Pronto`, `Em andamento`, `Bloqueado`, `Concluído`, `Cancelado`.

### 1.4 Definition of Ready

- Objetivo e critério de aceite claros.
- Dependências resolvidas ou explicitamente aceitas.
- Dados de negócio validados quando a história usa catálogo/taxa/horário.
- Contrato de API acordado quando há endpoint novo.
- Design de referência identificado.
- Estratégia de teste definida.

### 1.5 Definition of Done

- Código implementado na menor mudança coerente.
- Teste automatizado novo/alterado passando.
- `make fmt`, `make lint`, `make test`, `make docs-check` e `make design-check` passando.
- Documentação atualizada.
- Acessibilidade básica verificada.
- Nenhuma PII em log.
- Revisão de código aprovada.
- Evidência de teste ou print quando for UI.

---

## 2. Caminho crítico e fatias de entrega

### 2.1 Caminho crítico

```text
E0 (dados/conteúdo)
  → E2 (catálogo)
  → E3 (carrinho/checkout)
  → E4 (pedido/WhatsApp)
  → E7 (operação de pedidos)
  → E9 (qualidade/segurança)
  → E10 (deploy/go-live)
```

E6 (admin auth/catálogo) pode começar em paralelo a E2/E3, mas E7 depende de E6. E8 pode rodar em paralelo a partir de E2.

### 2.2 Fatias verticais

| Fatia | Conteúdo | Critério de demonstração |
|---|---|---|
| A — Catálogo somente leitura | E2 + parte de E8 | Cardápio real navegável em staging |
| B — Carrinho e cotação | E3 | Carrinho persistente e total server-side |
| C — Pedido e WhatsApp | E4 | Pedido persistido, idempotente e handoff |
| D — Admin de catálogo | E6 | Operador altera produto/zona/loja com login |
| E — Operação e acompanhamento | E5 + E7 | Fila, status e link público funcionando |
| F — Lançamento | E8 + E9 + E10 | Checklist de go-live completo |

---

## 3. Resumo dos épicos

| Épico | Objetivo | Prioridade | Tamanho | Depende de |
|---|---|---|---|---|
| E0 — Descoberta e conteúdo | Validar dados e fechar decisões | P0 | G | — |
| E1 — Fundação e entrega | CI, fixtures, observabilidade e E2E base | P0/P1 | M | E0 parcial |
| E2 — Catálogo | Modelo, API e storefront do cardápio | P0 | GG | E0, E1 |
| E3 — Carrinho e checkout | Carrinho, cotação e formulário | P0 | GG | E2 |
| E4 — Pedido e WhatsApp | Persistência, idempotência e handoff | P0 | GG | E3 |
| E5 — Acompanhamento | Link público e timeline | P1 | M | E4 |
| E6 — Admin auth e catálogo | Login, papéis e gestão | P0 | GG | E1, E2 |
| E7 — Operação de pedidos | Fila, detalhe, status e auditoria | P0 | GG | E4, E6 |
| E8 — Conteúdo, SEO, A11y e LGPD | Institucional, metadados, acessibilidade e privacidade | P1 | G | E2, E6 |
| E9 — Qualidade e segurança | Testes, E2E, segurança e performance | P0 | GG | E2–E7 |
| E10 — Deploy e go-live | Ambientes, backup, monitoramento e lançamento | P0 | G | E9 |
| E11 — Pós-lançamento | Medição, correções e evolução | P2 | M | E10 |
| E12 — Conformidade com o design system | Corrigir os desvios da auditoria de 25/11/2026 | P1/P2 | M | E4, E6, E8 |
| E13 — Histórico do cliente | Consultar pedidos anteriores por token no navegador | P1 | M | E4, E8 |
| E14 — Modal e ajustes de UI | Cadastro em modal, checkboxes e experiência mobile | P1/P2 | M | E6, E7 |
| E15 — Navegação por categorias | Seções, barra sticky e scroll spy no cardápio | P1 | M | E2 |
| E16 — Instalação do PWA | Instalação confiável e descobrível em Android, iOS e desktop | P0/P1 | M | E1, E4, D-064 |

---

## 4. Épico 0 — Descoberta e conteúdo

**Objetivo:** eliminar dúvidas de negócio que tornariam o catálogo e o checkout inventados.

**Fora do escopo:** implementar código de produto.

| ID | História | Prioridade | Tam. | Aceite |
|---|---|---|---|---|
| US-001 | Validar catálogo, preços, opções e adicionais | P0 | G | Cliente confirma item por item; grupos de opções e adicionais documentados; divergências do site de referência resolvidas |
| US-002 | Validar zonas, taxas, prazo e horários | P0 | M | Lista de bairros/taxas e horários aprovada; feriados definidos; retirada confirmada |
| US-003 | Validar contatos, endereço, pagamento e WhatsApp | P0 | M | WhatsApp, endereço, Instagram, Pix/cartão/dinheiro e regra de troco confirmados |
| US-004 | Aprovar marca, fotos, alergênicos e textos | P0 | M | Logo, fotos, descrições, alergênicos e textos legais aprovados com direito de uso |
| US-005 | Fechar hospedagem, domínio, CI e retenção | P0 | M | Responsáveis e decisões registrados em `13-decisoes-e-pendencias.md` |

**Tarefas:**

- [ ] Preencher identificação, prazo, prioridade e solicitante em `../briefing/chamado.md`.
- [ ] Percorrer o snapshot de `12-referencia-ola-click.md` com o cliente.
- [ ] Separar dado confirmado, dado a confirmar e dado fictício.
- [ ] Registrar aprovação de conteúdo e imagens.
- [ ] Atualizar `03-prd.md` e `05-modelo-de-dados.md` se o modelo mudar.

---

## 5. Épico 1 — Fundação e entrega

**Objetivo:** transformar o esqueleto da Fase 1 em base repetível de desenvolvimento e validação.

| ID | História | Prioridade | Tam. | Aceite |
|---|---|---|---|---|
| US-010 | Pipeline de CI | P0 | M | PR roda fmt, lint, testes, docs, design-check e build; falha bloqueia merge |
| US-011 | Observabilidade base | P1 | M | Request ID, logs JSON, health checks e correlação; sem PII |
| US-012 | Fixtures e seed de desenvolvimento | P0 | M | `brocados_dev` e `brocados_test` separados; reset idempotente; dados fictícios marcados |
| US-013 | Harness E2E | P1 | M | Playwright sobe ambiente isolado e executa um smoke de cardápio |

**Status em 25/11/2026:** US-010 e US-012 concluídos. US-013 com harness pronto e smoke da home + navegação para o cardápio em desktop/mobile, além do fluxo de compra e do acesso por papel. US-011 entregue no esqueleto (request ID, logs JSON e health checks), com teste de correlação e mascaramento de PII em `backend/internal/httpapi/router_test.go`. Falta apenas preview por PR.

**Tarefas:**

- [x] Monorepo, Docker Compose, health checks e build offline.
- [x] Testes iniciais de backend, frontend, docs e design system.
- [x] Hook de pre-commit.
- [x] Configurar CI no GitHub Actions (D-016).
- [x] Criar script de seed/reset com teste.
- [x] Configurar Playwright no CI.
- [ ] Definir preview por PR.
- [x] Documentar variáveis e secrets de CI.

---

## 6. Épico 2 — Catálogo

**Objetivo:** entregar categorias, produtos, opções, adicionais e zonas com API e storefront.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-020 | Modelo e repositórios de catálogo | P0 | G | E0 | Coleções, índices e testes de repositório com Mongo real |
| US-021 | API pública de catálogo | P0 | M | US-020 | `GET /menu` e `GET /delivery-zones` filtram ativos; testes de handler |
| US-023 | Home e cardápio | P0 | G | US-021 | Home, busca, filtros, grid e esgotado; estados completos; testes |
| US-024 | Detalhe e personalização | P0 | G | US-021 | Opções obrigatórias, min/máx, adicionais e preço; testes |
| US-025 | Informações da loja | P1 | M | US-021 | **Concluída** — `GET /store` com status efetivo/`nextOpeningAt`, home com status e painel com preview; testes |

**Status em 23/11/2026:** US-020 a US-025 concluídas. O catálogo público tem `GET /menu` e `GET /delivery-zones`; a home e o cardápio consomem catálogo e status; o detalhe tem personalização; `GET /store` calcula status efetivo e `nextOpeningAt` em `America/Fortaleza`, e o painel exibe o preview na configuração da loja.

**Tarefas técnicas:**

- [x] Definir tipos de domínio para categoria, produto, opção, adicional e zona.
- [x] Implementar validação de slug, preço, ordem e vínculos.
- [x] Criar índices idempotentes.
- [x] Implementar `GET /menu`, `GET /delivery-zones`.
- [x] Implementar filtros de ativos e disponibilidade.
- [x] Criar stores e services tipados no frontend.
- [x] Criar `ProductCard`, `CategoryPill`, `OptionGroup`, `AddonRow`, `PriceText`.
- [x] Implementar busca sem acento/caixa.
- [x] Testar produto esgotado, categoria vazia e erro de leitura no backend.
- [x] Testar busca sem resultado, erro de rede, retry e estados vazios no frontend.
- [x] Atualizar contrato da API.

---

## 7. Épico 3 — Carrinho e checkout

**Objetivo:** permitir montar o pedido, cotar no servidor e preencher o checkout sem perder dados.

**Status em 27/11/2026:** US-030 concluída (`useCartStore` com schema `v1`, persistência de IDs/escolhas/quantidades, limpeza de versões antigas e validação contra o catálogo), US-031 concluída (`/carrinho` com `CartLine`, `CartSummary` e `QuantityStepper`, quantidade, remoção, limpeza, estado vazio e subtotal), US-032 concluída (`POST /orders/quote` com validação de itens, opções, adicionais, zona e status da loja; totais calculados no servidor por `domain.BuildQuote`; sem persistência) e US-033/US-034 concluídas (`/checkout` com entrega/retirada, zona, endereço, pagamento, troco, validação por campo, foco no primeiro erro, cotação no servidor, bloqueio de envio e estados de carregamento/erro/sucesso). O CTA “Continuar” do carrinho leva ao checkout. Desde 26/11/2026 o carrinho não carrega zonas nem mostra taxa estimada; taxa e total vêm da cotação da US-032 depois da escolha de entrega/retirada e zona (D-035), sem requisição incompleta após recarregar a página (D-036). Desde 26/11/2026, após o pedido gravado o checkout salva no navegador entrega/retirada, zona, nome, telefone, endereço e pagamento para o próximo pedido; observação e troco ficam de fora, e a zona salva é descartada se deixar de existir (D-037). Também desde 26/11/2026 o servidor grava, de forma best-effort depois do pedido, um perfil de conveniência por telefone, com opt-out no checkout, retenção de 24 meses e resumo no detalhe administrativo (US-036/D-038). Ainda em 26/11/2026 o checkout passou a identificar o cliente primeiro e, com a opção de conveniência habilitada, consulta `POST /customers/profile` para preencher entrega, endereço, zona e pagamento quando o telefone não corresponde às preferências locais; a resposta é mínima, limitada e não substitui a cotação autoritativa (D-039). Em 27/11/2026, o Pix passou a ser cobrado depois da gravação: o checkout apenas escolhe a forma de pagamento e a confirmação exibe BR Code e QR Code locais com o `totalCents` persistido, TXID `***`, chave/nome/cidade configurados pelo owner e publicados por `GET /store` somente quando ativos (US-038/D-053); o envio do pedido continua dependente da gravação no servidor antes do handoff.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-030 | Store do carrinho | P0 | M | US-024 | Persiste IDs/quantidades/escolhas; versão; testes |
| US-031 | UI do carrinho | P0 | M | US-030 | Quantidade, remover, limpar, vazio e subtotal sem taxa; testes |
| US-032 | API de cotação | P0 | M | US-021 | `POST /orders/quote` valida e devolve totais; sem persistir; testes |
| US-033 | Formulário de checkout | P0 | G | US-031, US-032 | Delivery/retirada, zona, endereço, pagamento, troco e validação; testes |
| US-034 | Revisão e envio | P0 | M | US-033 | Total cotado, bloqueio de envio, estados de erro e sucesso |
| US-035 | Preferências do checkout | P1 | M | US-033, US-034 | Salvar automaticamente após pedido gravado; observação e troco de fora; apagar em `/privacidade`; testes |
| US-036 | Perfil de conveniência no servidor | P1 | G | US-034, US-035 | Perfil por telefone normalizado após pedido gravado; sem observação/troco; opt-out; retenção 24 meses; resumo no detalhe admin; testes |
| US-037 | Consulta de conveniência por telefone | P1 | M | US-036 | `POST /customers/profile` com opt-in no checkout, resposta mínima, sem taxa/histórico, limites por IP e telefone; checkout preenche demais etapas pelo telefone; testes |
| US-038 | Pix cobrado na confirmação | P1 | M | US-034 | Checkout escolhe `pix`; confirmação gera BR Code estático local a partir do `totalCents` gravado, QR PNG e Copia e Cola, TXID `***`, chave/recebedor configuráveis somente pelo owner, sem gateway/confirmação automática; testes |

**Tarefas técnicas:**

- [x] Definir schema versionado do carrinho.
- [x] Implementar `useCartStore` com setup e testes.
- [x] Validar IDs contra o catálogo carregado.
- [x] Criar `CartLine`, `CartSummary`, `QuantityStepper`.
- [x] Implementar cotação no backend com as mesmas regras do pedido.
- [x] Criar `CheckoutForm` com validação e erros por campo (helpers puros em `features/checkout`).
- [x] Normalizar telefone no cliente e no servidor.
- [x] Implementar troca de delivery/retirada e troca de zona.
- [x] Testar loja fechada, zona inativa, item esgotado e troco inválido.
- [x] Criar domínio e repositório do perfil por telefone com índice único e TTL de 24 meses.
- [x] Integrar escrita best-effort após o pedido e leitura somente no detalhe administrativo.
- [x] Testar opt-out, falha de escrita, replay idempotente e ausência de observação/troco no perfil.
- [x] Preservar carrinho em falha.
- [x] Salvar preferências do checkout apenas após pedido gravado, sem observação nem troco (US-035).
- [x] Validar preferências ao carregar e oferecer exclusão em `/privacidade` (US-035).
- [x] Expor consulta de conveniência mínima por telefone com limites por IP e telefone (US-037).
- [x] Consultar o perfil no checkout quando o telefone não corresponde às preferências locais (US-037).
- [x] Gerar BR Code/QR local na confirmação com total gravado, TXID `***` e CRC validados (US-038).
- [x] Configurar chave, nome e cidade do Pix somente como owner, com publicação mínima em `GET /store` e auditoria sem valores (US-038).

---

## 8. Épico 4 — Pedido e WhatsApp

**Objetivo:** criar o pedido persistido, idempotente e com handoff recuperável.

**Status em 25/11/2026:** US-040 concluída (`POST /orders` recalcula o total com `domain.BuildQuote`, persiste snapshot com número via contador atômico, `publicId` opaco, índices únicos e `201` com `Location`), US-041 concluída (chave de 16 a 128 caracteres, `requestHash` canônico, replay `200` com `Idempotent-Replayed` e conflito `409`), US-042 concluída (link `wa.me` gerado após a persistência, com reenvio na mesma sessão), US-043 concluída (`/pedido/:publicId` mostra número/status/totais e limpa o carrinho somente após sucesso). US-044 parcial: o E2E confirma que o link de handoff continua disponível após recarregar; falta injetar falha de envio/retry.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-040 | Criação de pedido | P0 | G | US-032 | Servidor recalcula e persiste snapshot; `201` + `Location`; testes |
| US-041 | Idempotência | P0 | M | US-040 | Mesma chave/corpo não duplica; conflito retorna `409`; testes |
| US-042 | Handoff WhatsApp | P0 | M | US-040 | URL com mensagem; falha preserva pedido; reenvio; testes |
| US-043 | Confirmação e limpeza do carrinho | P0 | M | US-040 | Carrinho limpo só após sucesso; confirmação com número e link |
| US-044 | Resiliência de rede | P0 | M | US-043 | Retry idempotente; dados preservados; mensagens claras |

**Tarefas técnicas:**

- [x] Implementar `POST /orders` com validação completa.
- [x] Gerar `number` via contador atômico.
- [x] Gerar `publicId` com 128 bits.
- [x] Calcular e congelar snapshot.
- [x] Criar índice único de `idempotencyKey` e gravar `requestHash` canônico.
- [x] Retornar `200` no replay idempotente.
- [x] Montar `whatsappUrl` sem logar.
- [x] Criar tela de confirmação e botão de reenvio.
- [ ] Testar falha de Mongo, falha de link e duplo clique (injeção de falha de handoff ainda pendente no E2E).
- [x] Testar concorrência com a mesma chave (repository + E2E de replay e conflito).

---

## 9. Épico 5 — Acompanhamento

**Objetivo:** permitir consulta pública segura do pedido.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-050 | API pública de acompanhamento | P1 | M | US-040 | Concluída: status/itens/total sem PII sensível; limite de 60/min por IP; testes |
| US-051 | Tela de acompanhamento | P1 | M | US-050 | Timeline, atualização, não encontrado e erro; testes |
| US-052 | Reenvio de WhatsApp | P1 | P | US-042 | Link completo disponível na confirmação imediata; após recarregar, contato da loja com número do pedido |

**Tarefas técnicas:**

- [x] Definir resposta pública mínima (US-050).
- [x] Ocultar telefone, endereço, observação e `_id` (US-050).
- [x] Implementar rate limit de 60/min por IP (US-050).
- [x] Atualizar contrato.
- [ ] Criar `OrderStatusTimeline` como componente dedicado (US-051).
- [ ] Testar ID inválido, ID inexistente e status final.

---

## 10. Épico 6 — Admin: autenticação e catálogo

**Objetivo:** dar autonomia segura à operação.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-060 | Autenticação admin | P0 | G | E1 | **Concluída** — login/logout/me, Argon2id, cookie, rate limit, CSRF; testes |
| US-061 | Shell e guard do admin | P0 | M | US-060 | **Concluída** — rotas lazy, guard, 401/403, menu por papel; testes |
| US-022 | API admin de catálogo | P0 | G | US-020, US-060 | **Concluída** — CRUD paginado de categorias/produtos/adicionais/zonas; validação, autorização, CSRF, auditoria e testes |
| US-062 | Gestão de produtos | P0 | G | US-022, US-061 | **Concluída** — lista com busca/filtro/paginação, formulário com preço em reais, opções, adicionais, disponibilidade/destaque/ativo e testes |
| US-063 | Categorias e adicionais | P0 | G | US-022, US-061 | **Concluída** — CRUD no painel com slug, ordem, ativo e testes; preço do adicional convertido para centavos |
| US-064 | Zonas e taxas | P0 | M | US-022, US-061 | **Concluída** — CRUD no painel, taxa digitada em reais e enviada em centavos, ativo e testes |
| US-065 | Configuração da loja (API) | P0 | M | US-061 | **Concluída** — `GET/PATCH /admin/store`, validação de horários em `America/Fortaleza`, E.164, auditoria, tela com kill switch e intervalos por dia, e testes |
| US-066 | Usuários e papéis | P1 | M | US-060 | **Concluída** — owner cria/edita/desativa; último owner protegido; auditoria sem PII; testes |
| US-067 | Upload de imagem de produto | P1 | M | US-022, US-062 | **Concluída** — `POST /admin/uploads` em MongoDB, leitura pública em `/uploads/{id}`, campo textual que aceita caminhos relativos do seed, prévia, validação de tipo/tamanho e testes (D-045) |

**Tarefas técnicas:**

- [x] Implementar Argon2id e política de senha (US-060).
- [x] Implementar sessão com TTL e rotação (US-060).
- [x] Implementar CSRF por Origin/Referer (US-060).
- [x] Criar middleware de auth e autorização (US-060).
- [x] Rate limit de login por IP+e-mail (US-060).
- [x] Implementar CRUD admin de categorias, produtos, adicionais e zonas (US-022).
- [x] Criar `AdminShell` e a tela de login (US-061).
- [x] Implementar `GET/PATCH /admin/store` com validação e auditoria (US-065).
- [x] Criar componentes de filtro, listagem e paginação do catálogo (US-062 a US-064).
- [x] Criar formulários com validação por campo e conversão de centavos (US-062 a US-065).
- [x] Persistir imagens em `uploads` com auditoria e servir por `/uploads/{id}` (US-067).
- [x] Aceitar URL absoluta e caminho relativo no campo de imagem do produto (US-067).
- [ ] Criar `DataTable` e `AdminPageHeader` se novas telas justificarem a abstração.
- [x] Implementar auditoria nas mutações de catálogo e configuração da loja (US-022/US-065).
- [x] Implementar `GET/POST/PATCH /admin/users` com autorização owner, auditoria e proteção do último owner (US-066).
- [x] Criar telas admin de usuários e conta (US-066).
- [x] Testar acesso anônimo e papel errado no guard e no E2E (US-061).
- [x] Testar sessão encerrada por logout no E2E; expiração ociosa/absoluta permanece coberta por teste de unidade.

---

## 11. Épico 7 — Operação de pedidos

**Objetivo:** permitir que a operação receba, acompanhe e finalize pedidos sem erro.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-070 | Fila de pedidos | P0 | G | US-040, US-060 | **Concluída** — API com lista/filtros/paginação e painel com busca, filtros, paginação, cliente, contato, itens e valores |
| US-071 | Detalhe do pedido | P0 | M | US-070 | **Concluída** — API e tela com snapshot, cliente, endereço, pagamento e histórico |
| US-072 | Transições de status | P0 | G | US-071 | **Concluída** — Matriz válida, `409` inválido, motivo de cancelamento, auditoria e ações contextuais no painel |
| US-073 | Auditoria | P1 | M | US-072 | **Concluída** — Owner consulta mutações sem PII; filtros por ator/entidade/ação/data; tela somente leitura e testes |
| US-074 | Atualização em tempo real | P2 | M | US-070 | **Concluída** — WebSocket autenticado na fila/detalhe e público no acompanhamento; eventos mínimos sem PII, reconexão com backoff e refetch HTTP; D-040 |
| US-075 | Webhook de notificações | P2 | M | US-040, US-072 | **Concluída** — Configuração owner-only, POST best-effort com `{number, storeNumber, message}` em toda criação/transição persistida, sem retry e sem PII em logs; D-042, D-046 |
| US-076 | Seleção de eventos do webhook | P2 | S | US-075 | **Concluída** — Owner habilita criação e cada status mapeado no painel; servidor valida e filtra o disparo, configuração antiga continua enviando todos e cabeçalho permanece genérico; D-048 |
| US-077 | Exclusão manual de pedido | P2 | S | US-070 | **Concluída** — Owner exclui fisicamente qualquer pedido na fila após confirmação; API responde `204`, auditoria sem PII e evento `order.deleted` apenas no painel; D-051 |
| US-078 | Notificação visual e sonora de status | P2 | S | US-074 | **Concluída** — Mudança real de status gera `StatusToast` e som curto no acompanhamento e no painel; conexão, carga inicial e duplicatas silenciosas; D-052 |
| US-079 | Notificações globais de pedido | P2 | M | US-074, US-078 | **Concluída** — AdminShell centraliza uma conexão WebSocket e `StatusToast` em todas as telas do painel; cliente monitora pedidos abertos por token em todas as telas públicas e notifica mudanças reais de status sem duplicar a tela de acompanhamento; D-060 |

**Tarefas técnicas:**

- [x] Implementar listagem com filtros allowlist.
- [x] Mascarar PII na lista; detalhe autorizado.
- [x] Implementar máquina de estados no domínio.
- [x] Gravar `statusHistory`, timestamps e auditoria.
- [x] Criar ações contextuais por status e as telas admin de fila/detalhe.
- [x] Testar todas as transições e concorrência.
- [x] Implementar `GET /admin/audit-logs` e a tela somente leitura (US-073).
- [x] Publicar mudanças de status em WebSocket e assinar os canais na fila, no detalhe e no acompanhamento (US-074).
- [x] Persistir configuração de webhook e criar endpoint owner-only com auditoria sem URL (US-075).
- [x] Disparar POST assíncrono e best-effort na criação e em toda transição persistida, sem duplicar replay (US-075).
- [x] Criar tela de integrações com URL e ativação, papéis e testes (US-075).
- [x] Persistir e validar a seleção de eventos, filtrar o notificador e expor checkboxes no painel owner-only (US-076).
- [x] Excluir pedido no banco com confirmação no painel, auditoria mínima e evento administrativo sem PII (US-077).
- [x] Notificar mudança real de status com toast acessível e som gerado no navegador, sem aviso em conexão ou duplicata (US-078).
- [x] Centralizar a conexão administrativa no shell e monitorar pedidos abertos no cliente em todas as telas públicas, com dedupe e sem duplicar o acompanhamento aberto (US-079).

---

## 12. Épico 8 — Conteúdo, SEO, acessibilidade e LGPD

**Objetivo:** deixar a V1 apresentável, encontrável, acessível e legalmente defensável.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-080 | Páginas institucionais e legais | P1 | M | E0 | Parcial: `/contato`, `/privacidade`, `/termos`, `/creditos`, 404 e rodapé entregues; contato usa apenas `GET /store`; privacidade e termos detalhados em 25/11/2026 a partir de modelos externos adaptados ao fluxo real e publicados em 25/11/2026 (D-033), com canal do titular em `/contato`; créditos preenchidos com dados do currículo do autor (D-032) e publicados sem `noindex` (D-033) |
| US-081 | SEO e dados estruturados | P1 | M | US-023 | Parcial: título/descrição/robots por rota, JSON-LD `Restaurant`/`Menu`/`Product`, `robots.txt`, sitemap e canonical por rota entregues; falta validar domínio/SEO em produção |
| US-082 | Acessibilidade | P1 | G | US-023, US-033, US-061 | Parcial: rótulos/`aria-describedby` no checkout, alvos de 44 px no rodapé, aviso de conexão e foco preservados; spec axe no Playwright cobre páginas públicas críticas e login; falta executar em ambiente com MongoDB e ampliar para fluxos autenticados/dinâmicos |
| US-083 | Imagens e performance | P1 | M | US-023 | Concluída no seed: WebP/AVIF, dimensões, lazy, fontes self-hosted e validação no design-check; fotos definitivas dependem do cliente |
| US-084 | Consentimento e analytics | P2 | M | US-080 | Concluída em 27/11/2026 com waiver: GTM padrão em todas as visitas, sem PII no `dataLayer`, nonce por resposta e política de privacidade atualizada (D-050) |

**Status em 25/11/2026:** o cliente HTTP central aplica timeout configurável (`VITE_HTTP_TIMEOUT_MS`, padrão 10 s) e o cabeçalho exibe aviso de conexão perdida sem PII; a home mostra status efetivo, prazo e contato a partir de `GET /store`; o dashboard do painel usa indicadores reais com estado neutro quando a fonte falha.

**Tarefas técnicas:**

- [x] Criar rotas e páginas institucionais/legais com conteúdo provisório (textos finais dependem de aprovação).
- [x] Implementar metadados por rota sem dependência adicional (`src/router/meta.ts`).
- [x] Gerar JSON-LD `Restaurant`, `Menu` e `Product` com dados de `GET /store` e `GET /menu`.
- [x] Publicar `robots.txt` protegendo admin, carrinho, checkout e acompanhamento.
- [x] Gerar sitemap e URL canônica com domínio definido (usa domínio de produção D-063; `VITE_SITE_URL` pode sobrescrever).
- [x] Adicionar spec axe no Playwright para telas críticas públicas e login (`frontend/e2e/accessibility.spec.ts`).
- [ ] Executar axe em ambiente com MongoDB/Playwright e ampliar para fluxos autenticados/dinâmicos.
- [x] Corrigir rótulos e associações de erro no checkout e alvos de toque no rodapé.
- [x] Self-host de fontes com licenças e `font-display: swap`.
- [x] Gerar variantes WebP/AVIF das imagens do seed e validar no `make design-check`.
- [x] Retenção documentada e canal do titular publicado em `/contato` em 25/11/2026 (D-033).
- [x] Google Tag Manager instalado em 27/11/2026 com nonce por resposta e validação no CI (D-050).

---

## 13. Épico 9 — Qualidade e segurança

**Objetivo:** provar que os fluxos críticos funcionam e que o sistema resiste a erro e abuso.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-090 | Testes de backend | P0 | G | E2–E7 | Service, handler e repository com Mongo real; `-race` |
| US-091 | Testes de frontend | P0 | G | E2–E7 | Stores, componentes e services; Vitest |
| US-092 | E2E crítico | P0 | G | US-040, US-072 | Fluxo completo em `e2e/checkout.spec.ts` e cenários de falha em `e2e/failure-scenarios.spec.ts`; execução depende de MongoDB local |
| US-093 | Segurança e privacidade | P0 | M | US-060, US-040 | Concluída: rate limits do contrato, CSRF, auth, enumeração e scrub de PII em logs; testes cobrem correlação e mascaramento |
| US-094 | Performance e carga | P1 | M | E2–E7 | Orçamentos de `03-prd.md` medidos; gargalos corrigidos |

**Tarefas técnicas:**

- [x] Criar matriz de testes de `09-qualidade-e-testes.md`.
- [ ] Configurar testcontainers.
- [x] Configurar Playwright.
- [x] Cobrir concorrência de idempotência, falha de persistência, handoff indisponível, sessão expirada e PII em logs.
- [x] Revisar logs e mascaramento.
- [x] Cobrir no E2E loja fechada, esgotado, zona inativa, retirada, troco, idempotência, transição inválida e sessão encerrada.
- [ ] Injetar falha de handoff/retry e testar troco inválido e duplo clique no E2E.
- [ ] Rodar teste de carga básico.
- [ ] Registrar evidências no PR.

---

## 14. Épico 10 — Deploy, operação e go-live

**Objetivo:** publicar com domínio, TLS, backup, monitoramento e rollback.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-100 | Staging/preview | P0 | M | E9 | Deploy automático, banco isolado e smoke test |
| US-101 | Produção e domínio | P0 | G | US-100 | TLS, same-origin, headers, cookies `Secure`, índices |
| US-102 | Backup e restauração | P0 | M | US-101 | Backup diário e restore testado com evidência |
| US-103 | Monitoramento e alertas | P0 | M | US-101 | Health, 5xx, latência, pedidos e backup |
| US-104 | Go-live | P0 | M | US-102, US-103 | Checklist assinado; operação treinada; rollback definido |

**Tarefas técnicas:**

- [ ] Definir provedor e topologia.
- [ ] Configurar secrets.
- [ ] Configurar domínio/TLS.
- [ ] Criar índices em produção.
- [ ] Testar restore.
- [ ] Criar dashboards e alertas.
- [ ] Escrever runbooks.
- [ ] Treinar operação.
- [ ] Executar checklist de `10-operacao-e-lancamento.md`.

---

## 15. Épico 11 — Pós-lançamento

**Objetivo:** medir, corrigir e evoluir com dados reais.

| ID | História | Prioridade | Tam. | Aceite |
|---|---|---|---|---|
| US-110 | Revisão das duas primeiras semanas | P2 | M | Funil, erros, pedidos perdidos e atritos revisados |
| US-111 | Melhorias de conversão | P2 | M | Hipóteses priorizadas com dados, sem PII |
| US-112 | Roadmap seguinte | P2 | P | Itens fora da V1 reavaliados |

---

## 16. Épico 12 — Conformidade com o design system

**Origem:** `14-auditoria-design-system.md`, auditoria realizada em 25/11/2026.  
**Objetivo:** eliminar os desvios entre as telas implementadas e `07-design-system-e-experiencia.md` sem alterar o protótipo ou os tokens sem aprovação de design.  
**Fora do escopo:** mudanças de padrão visual. As decisões abertas do §14 do documento de design continuam em `13-decisoes-e-pendencias.md`.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-120 | Tela de pedido conforme o planejado | P1 | M | US-050, US-051 | Título varia por estado; timeline e contato da loja presentes; aviso de pedido registrado mesmo sem link do WhatsApp; 404 não revela dados; testes cobrem sucesso, erro e recarga |
| US-121 | Dashboard operacional completo | P1 | M | US-065, US-070 | Kill switch acionável com auditoria; pedidos por status; produtos disponíveis/total; prazo de entrega; pedidos recentes com link para o detalhe; sem PII; testes e evidência em 375/1280 px |
| US-122 | Checkout conforme o §5.5 | P1 | P | US-033, US-034 | Nenhum `var(--…)` inexistente; etapa “Revisão e envio” explícita com total cotado e botão de envio; retirada continua com etapa de endereço oculta; testes atualizados |
| US-123 | Gate de tokens inexistente | P1 | P | US-010 | `scripts/check_design_system.py` falha quando o frontend usa `var(--token)` não declarado; teste unitário cobre token válido e inválido; `make design-check` continua passando |
| US-124 | Acessibilidade dos formulários admin e do shell | P1 | M | US-061, US-062, US-065, US-066 | Concluída em 25/11/2026: erros associados por `aria-describedby`/`aria-invalid`, landmark `<main>` único, skip-link funcional, foco visível e alvos de 44 px preservados; testes de DOM |
| US-125 | Status fechado e carrinho persistente | P2 | M | US-023, US-065 | Concluída em 25/11/2026: “Loja fechada” em cor neutra no painel, barra fixa de carrinho no mobile com contagem e subtotal, aviso de que o pedido não pode ser concluído na home; prints em 375/1280 px |
| US-126 | Conteúdo e decisões pendentes de design | P2 | P | US-080, E0 | Concluída em 25/11/2026: páginas legais com data de rascunho e publicação pendente de E0, posteriormente publicadas em 25/11/2026 (D-033); emojis removidos do seed; drawer completo no painel mobile após decisão registrada; tokens mantidos; testes de conteúdo, seed e drawer |

**Tarefas técnicas:**

- [x] AUD-01: título dinâmico em `frontend/src/views/OrderView.vue` com microcopy do `07` §9.
- [x] AUD-02: componente/timeline pública e bloco de contato em `OrderView.vue`, reaproveitando `GET /store`.
- [x] AUD-03: ação de kill switch no dashboard via `PATCH /admin/store`, com confirmação e auditoria.
- [x] AUD-03: agregações de status, disponíveis/total, prazo e pedidos recentes no dashboard.
- [x] AUD-04: substituir `--bg-base` por `--bg-input` no checkout.
- [x] AUD-14: detectar token `var(--…)` inexistente no validador de design system e testar a falha.
- [x] AUD-07: numerar a revisão final como etapa no checkout e mover o envio para dentro dela.
- [x] AUD-05: associar erros aos inputs em `AdminCatalogForm`, `AdminProductForm`, `AdminStoreView` e `AdminUserForm`.
- [x] AUD-11: remover o `<main id="conteudo">` duplicado do shell ou das views, mantendo um único destino do skip-link.
- [x] AUD-06: trocar `--status-error` por cor neutra no badge “Loja fechada”.
- [x] AUD-08/AUD-09: barra fixa de carrinho no mobile e aviso de loja fechada na home.
- [x] AUD-10: privacidade e termos passaram a exibir data de rascunho (25/11/2026) e, após confirmação em 25/11/2026, a versão vigente com data de publicação e canal do titular em `/contato` (D-033).
- [x] AUD-12: emojis removidos dos nomes de categoria em `design-system/seed.json` após decisão de design (D-030); teste impede o retorno.
- [x] AUD-13: bottom nav de quatro atalhos substituído por drawer completo com todos os itens por papel, após decisão registrada em `13-decisoes-e-pendencias.md` (D-029).

**Ordem sugerida:** US-123 → US-120 → US-121 → US-122 → US-124 → US-125 → US-126. Nenhuma história entra em andamento sem teste automatizado previsto na Definition of Done da seção 1.5.

**Status em 25/11/2026:** US-123 concluída — validador de tokens inexistente com 3 testes novos (19 testes no total) e `--bg-base` substituído por `--bg-input`. US-120 concluída — título por estado, aviso de registro, `OrderStatusTimeline` com teste dedicado, contato da loja e mensagem genérica para `NOT_FOUND`; `OrderView.test.ts` cobre sucesso, recarga, finalização, carregamento, erro e 404. US-121 concluída — kill switch com confirmação, indicadores vindos da API, contagem por status e pedidos recentes sem PII; `AdminDashboardView.test.ts` cobre sucesso, alternância, status fechado, falha de fontes e contadores zerados, com prints em 375/1280 px. US-122 concluída — etapa final “Revisão e envio” com total cotado e botão dentro dela, numeração ajustada na retirada; `CheckoutView.test.ts` cobre sucesso, cotação falha e retirada, com prints em 375/1280 px. US-124 concluída — erros de campo associados nos quatro formulários administrativos, `<main>` duplicado removido do shell administrativo e alvos do skip-link tornados focáveis em todas as rotas; testes de DOM cobrem as associações e a estrutura. US-125 concluída — status fechado do painel em cor neutra, `CartSummaryBar` com contagem e subtotal na home mobile e aviso de indisponibilidade quando a loja está fechada; testes de DOM cobrem os três comportamentos. US-126 concluída — data de rascunho nas páginas legais, emojis removidos do seed, drawer completo no painel mobile com foco e fechamento acessíveis e decisões registradas em `13-decisoes-e-pendencias.md` (D-029 a D-031). Privacidade, termos e créditos publicados em 25/11/2026 (D-033), com canal do titular em `/contato` e `noindex` removido dos créditos. Épico 12 encerrado.

---

## 17. Épico 13 — Histórico do cliente

**Origem:** pedido do cliente para rever todos os pedidos feitos a qualquer momento, mesmo depois de sair da tela de acompanhamento.  
**Objetivo:** permitir consultar o histórico neste navegador sem login, usando token opaco emitido pelo servidor (D-041).  
**Fora do escopo:** consulta por telefone, cadastro com e-mail/senha e recuperação do histórico em outro dispositivo.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-130 | Emitir e reenviar token de acesso ao histórico | P1 | M | US-040 | `POST /orders` devolve `accessToken` na criação e no replay; só o hash é gravado; pedidos antigos são associados no replay; token inválido não cria pedido; testes de service, handler e repositório |
| US-131 | API de histórico paginado sem PII | P1 | M | US-130 | `GET /orders/history` exige `Bearer`, aceita `page`/`pageSize`, ordena por `createdAt` desc, devolve o formato mínimo do acompanhamento e `Cache-Control: no-store`; limites por IP e hash do token; testes de handler e service |
| US-132 | Tela pública “Meus pedidos” | P1 | M | US-131, US-050 | Rota `/meus-pedidos` no header; lista com número, status, itens, total e link para o `publicId`; estados de carregamento, vazio, erro e paginação; token salvo no checkout e apagado em `/privacidade`; textos legais atualizados; testes Vitest e evidência em 375/1280 px |

**Tarefas técnicas:**

- [x] HIS-01: `ORDER_ACCESS_SECRET` validado em produção e documentado em `.env.example` e Compose.
- [x] HIS-02: índice esparso por `accessTokenHash + createdAt` e leitura paginada no repositório.
- [x] HIS-03: storage versionado do token em `frontend/src/features/orders/orderAccessToken.ts`.
- [x] HIS-04: `get` aceita cabeçalhos adicionais; cliente de pedidos envia `Authorization` na criação e no histórico.
- [x] HIS-05: store `orderHistory`, view `/meus-pedidos`, link no header e limpeza em `/privacidade`.

**Status em 26/11/2026:** Épico 13 implementado. O cliente escolheu token no navegador como forma de identificação, aceitando que limpar dados ou trocar dispositivo remove o histórico local; nenhuma consulta usa telefone e a listagem não expõe PII.

---

## 18. Épico 14 — Cadastro do painel em modal e ajustes de UI

**Origem:** pedido do solicitante em 28/11/2026 para disponibilizar criação e edição em modal centralizado, sem sair da tela da lista.
**Objetivo:** manter a listagem visível e padronizar a abertura dos formulários com foco e fechamento acessíveis.
**Fora do escopo:** rotas próprias de criação/edição, mudança de contrato da API e alteração nas telas de configuração da loja, integrações ou conta.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-140 | Modal de cadastro no painel | P2 | M | US-062, US-066 | Produto, categoria, adicional, local/taxa e usuário abrem em `BaseModal` centralizado sobre a listagem; `role="dialog"` e `aria-modal`; ESC, overlay e botão fechar cancelam sem salvar; foco vai ao primeiro campo e retorna ao botão de origem; rolagem travada durante o modal; testes Vitest das cinco telas e do modal, e E2E de centramento/ESC em 375/1280 px |
| US-141 | Checkbox conforme o design system | P2 | P | US-062 | Todos os checkboxes usam 18×18 px e `accent-color: var(--brand-primary)`; selectors de input de texto não os estilizam; E2E valida produto, categoria e loja; sem mudança de semântica em seleções múltiplas, opt-in ou horários |
| US-142 | Fundação e navegação mobile do cliente | P1 | M | US-030, US-125 | `viewport-fit=cover` e `safe-area` em header, barra de carrinho, toast e drawer; `100dvh`; campos com 16 px abaixo de 768 px; barra inferior fixa com Início, Cardápio, Pedidos e Carrinho; produto e checkout escondem a barra; home mantém a barra de carrinho acima da navegação; rodapé termina acima das barras e spacer em fluxo reserva a altura com o fundo da página; testes Vitest da barra, do rodapé, do spacer e do shell |
| US-143 | Ergonomia mobile do painel | P1 | M | US-061, US-126, US-140 | Header mobile com marca e “Menu”; identidade e logout no fim do drawer completo, sem bottom nav; rolagem travada enquanto o drawer está aberto e fechamento ao navegar por histórico/rota programática; conteúdo com espaço para o toast; `BaseModal` com `dvh`, `safe-area` e `overscroll-behavior: contain`; sem scroll horizontal em 320/375 px e sem mudança de tokens; testes Vitest do shell e E2E do drawer e do modal em 375/1280 px |

**Tarefas técnicas:**

- [x] CAD-01: componente `BaseModal` com overlay, `role="dialog"`, `aria-modal`, `aria-labelledby`, foco preso, ESC, travamento da rolagem e retorno de foco.
- [x] CAD-02: remover títulos duplicados dos formulários e envolver os cinco formulários no modal.
- [x] CAD-03: atualizar testes das views para verificar título, diálogo e cancelamento por ESC.
- [x] DS-01: regra global de checkbox nativo 18×18 px com `accent-color: var(--brand-primary)`.
- [x] DS-02: excluir checkbox dos seletores genéricos de input em catálogo, produto, loja e Pix.
- [x] DS-03: E2E de cor e dimensão nos formulários de produto, categoria e loja.
- [x] MOB-01: viewport com `viewport-fit=cover`, `100dvh` e `safe-area` no header, barra de carrinho, toast e drawer; rodapé terminando acima das barras fixas.
- [x] MOB-02: campos de texto com 16 px no mobile para evitar o zoom automático do iOS.
- [x] MOB-03: `MobileTabBar` fixa com Início, Cardápio, Pedidos e Carrinho; produto e checkout escondem a barra e a home mantém a barra de carrinho acima dela.
- [x] ADM-01: identidade e logout movidos para o fim do drawer mobile, com o header reduzido a marca e “Menu”.
- [x] ADM-02: rolagem travada no drawer, fechamento em troca de rota e espaço inferior reservado para o toast.
- [x] ADM-03: `BaseModal` com `100dvh`, `safe-area` e `overscroll-behavior: contain`; testes Vitest e E2E em 375/1280 px.

**Status em 28/11/2026:** US-140, US-141, US-142 e US-143 implementadas. Nenhuma rota, payload ou regra de negócio mudou; decisões registradas em D-054, D-055, D-056 e D-057.

---

## 19. Épico 15 — Navegação por categorias no cardápio

**Origem:** pedido do solicitante em 28/11/2026 para reproduzir no Brocados a organização por categorias e a navegação observadas em `menuaqui.com.br/burger-demo`.
**Objetivo:** transformar categorias em destinos de scroll dentro do cardápio, com barra sticky, destaque ativo e clique que reposiciona a página.
**Fora do escopo:** mudança de contrato da API, persistência, preços, disponibilidade e substituição da busca em grade única.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-144 | Seções e barra de categorias no cardápio | P1 | M | US-021, US-023 | `/cardapio` sem busca mostra uma seção por categoria com `id="categoria-<slug>"`, título e grade; `MenuCategoryNav` fica sticky abaixo do header, usa `CategoryPill` com `aria-pressed` e acompanha o scroll por limites de 10 px; clique destaca na hora e chama `scrollIntoView` com offset de 132/124 px; `?categoria` abre a âncora e acompanha o clique sem resetar scroll; busca continua filtrando em grade única; testes Vitest e E2E em 375/1280 px |

**Tarefas técnicas:**

- [x] CAT-01: extrair `categorySectionId` e a resolução da categoria ativa em `features/catalog/categorySections.ts`, com testes de table-driven dos limiares.
- [x] CAT-02: criar `useCategoryScrollSpy` com medição no mount/resize, pausa durante scroll programado e reativação por interação ou estabilidade.
- [x] CAT-03: criar `MenuCategoryNav` reaproveitando `CategoryPill`, sem token, cor ou componente visual novo.
- [x] CAT-04: converter `MenuView` de grade filtrada por categoria para seções âncora, mantendo busca, esgotado e contagem.
- [x] CAT-05: ajustar `scrollBehavior` para não devolver ao topo em mudança de query na mesma rota e cobrir com teste.
- [x] CAT-06: E2E de sticky e reposicionamento da seção em 375/1280 px.

**Status em 28/11/2026:** US-144 implementada; decisão registrada em D-059. Nenhuma API ou regra de negócio mudou.

---

## 20. Épico 16 — Instalação do PWA

**Origem:** D-064 entregou manifest, ícones, service worker e Web Push, mas a instalação no dispositivo ainda depende de o usuário achar o menu do navegador. Planejamento completo em `15-planejamento-instalacao-pwa.md`.  
**Objetivo:** garantir que o PWA seja instalável nos navegadores-alvo e que a instalação seja descobrível dentro do produto, sem depender de app nativo.  
**Fora do escopo:** publicação em lojas de aplicativos, app nativo, cache de `/api`, mudança de stack e novos dados de negócio.

| ID | História | Prioridade | Tam. | Depende de | Aceite |
|---|---|---|---|---|---|
| US-150 | Service worker com `fetch` sem cachear API | P0 | M | D-064 | `sw.js` registra handler `fetch`; navegação é network-first com fallback; assets do mesmo escopo usam cache com fallback; `/api/*` é sempre rede e nunca é gravado; `push` e `notificationclick` continuam iguais; teste do handler e E2E provam que resposta de `/api` não vem do cache |
| US-151 | Manifest completo para instalação | P0 | P | US-150 | Manifest ganha `id: "/"`, `orientation`, `categories` e `screenshots` (quando houver imagens reais); `name`, `short_name`, `start_url`, `scope`, `display` e ícones 192/512/maskable preservados; `make icons-check` passa; arquivo servido com `application/manifest+json` |
| US-152 | Metadados e ícone do iOS | P1 | P | US-151 | `index.html` com `apple-mobile-web-app-capable`, `apple-mobile-web-app-status-bar-style`, `apple-mobile-web-app-title` e `theme-color`; `icon-180.png` gerado do logo e usado em `apple-touch-icon`; `make icons`/`make icons-check` e unittest dos scripts cobrem o novo ícone |
| US-153 | Composable de instalação | P1 | M | US-150 | `usePwaInstall` captura `beforeinstallprompt` e expõe `canInstall`, `isInstalled` (`display-mode: standalone` e `navigator.standalone`), `promptInstall()` e `dismiss()`; dispensa persistida em storage versionado; nenhum acesso a `localStorage` fora do utilitário; testes unitários de Android, iOS, instalado e dispensado |
| US-154 | Convite de instalação acessível | P1 | M | US-153 | `InstallPrompt` com CTA “Instalar app” e “Agora não”, fallback iOS com passo a passo (Compartilhar → Adicionar à Tela de Início) e oculto quando instalado; `aria-live`, foco visível, alvo de 44 px, contraste AA e `prefers-reduced-motion`; apenas tokens do design system; testes Vitest e E2E com axe |
| US-155 | Exibição do convite na jornada | P1 | P | US-154 | Convite na home (abaixo da `CartSummaryBar`) e em `/meus-pedidos`; ausente em checkout, produto, tracking e painel; dispensa não volta na mesma versão; testes das views |
| US-156 | Verificação de instalabilidade | P1 | P | US-150, US-152, US-155 | Checklist do §3.4 de `15-planejamento-instalacao-pwa.md` preenchido com evidência em Chrome Android, Samsung Internet, Safari iOS, Chrome desktop e Edge; instalação e abertura em standalone confirmadas |
| US-157 | App shell offline e atualização | P2 | M | US-150 | Precache do app shell com cache versionado e limpeza na ativação; navegação network-first com fallback para `index.html`; `/api` nunca cacheado; aviso “Nova versão disponível” via `controllerchange`; E2E offline da home e teste de que `/api` continua indo à rede |
| US-158 | Cobertura E2E do PWA | P1 | P | US-150, US-154 | `e2e/pwa.spec.ts` valida manifest com MIME correto, SW registrado com escopo `/`, convite e dispensa, e `display-mode` standalone simulado; roda em `make test-e2e` sem depender de push configurado |

**Tarefas técnicas:**

- [ ] PWA-01: adicionar handler `fetch` em `frontend/public/sw.js` com network-first e bloqueio explícito de `/api`.
- [ ] PWA-02: completar `frontend/public/manifest.webmanifest` com `id`, `orientation`, `categories` e `screenshots`.
- [ ] PWA-03: adicionar metas `apple-mobile-web-app-*` e `theme-color` em `frontend/index.html`.
- [ ] PWA-04: gerar `icon-180.png` e atualizar `scripts/generate_icons.py` e `scripts/check_pwa_icons.py`, com testes.
- [ ] PWA-05: criar `frontend/src/composables/usePwaInstall.ts` com teste dos estados Android, iOS, instalado e dispensado.
- [ ] PWA-06: criar storage versionado `frontend/src/features/pwa/installDismissal.ts` seguindo o padrão de `orderAccessToken.ts`.
- [ ] PWA-07: criar `frontend/src/components/InstallPrompt.vue` com variantes Android, iOS e instalado, e testes.
- [ ] PWA-08: exibir o convite em `HomeView.vue` e `MyOrdersView.vue`, com testes das views.
- [ ] PWA-09: cobrir acessibilidade do convite (axe) e validar `make design-check`.
- [ ] PWA-10: implementar precache do app shell, limpeza de cache antigo e aviso de nova versão (P2).
- [ ] PWA-11: criar `frontend/e2e/pwa.spec.ts` e integrar ao harness E2E.
- [ ] PWA-12: executar o checklist de instalabilidade em dispositivos e anexar evidência no PR.
- [ ] PWA-13: registrar a decisão em `docs/13-decisoes-e-pendencias.md` e atualizar `06`, `07`, `AGENTS.md` e `README.md`.
- [ ] PWA-14: rodar o gate completo (`make fmt`, `make lint`, `make test`, `make docs-check`, `make design-check`, `make config-check`, `make sentry-check`, `make analytics-check`, `make icons-check`).

**Ordem sugerida:** US-150 → US-151 → US-152 → US-153 → US-154 → US-155 → US-156 → US-158 → US-157. A Fase C (US-157) só entra se abrir o app sem rede for requisito de produto.

**Status em 10/12/2026:** épico planejado; nenhuma história iniciada. Lacunas, riscos e decisões pendentes estão em `15-planejamento-instalacao-pwa.md`.

---

## 21. Rastreabilidade requisito → história

| Requisito | Histórias |
|---|---|
| FR-STORE-01/02 | US-021, US-023, US-025 |
| FR-MENU-01/02 | US-021, US-023, US-144 |
| FR-PRODUCT-01/02/03 | US-024 |
| FR-CART-01/02 | US-030, US-031 |
| FR-CHECKOUT-01..05 | US-032, US-033, US-034 |
| FR-ORDER-01..06 | US-040, US-041, US-042, US-043, US-050, US-072 |
| FR-ADMIN-AUTH-01/02 | US-060, US-061 |
| FR-ADMIN-CAT-01/02 | US-022, US-062, US-063, US-067 |
| FR-ADMIN-ZONE-01 | US-064 |
| FR-ADMIN-STORE-01 | US-065 |
| FR-ADMIN-ORDER-01..03 | US-070, US-071, US-072 |
| FR-ADMIN-USERS-01 | US-066 |
| FR-ADMIN-AUDIT-01 | US-073 |
| FR-CONTENT-01/02 | US-080 |
| FR-SEO-01..03 | US-081 |
| FR-A11Y-01/02 | US-082 |
| FR-LGPD-01 | US-080, US-093 |
| FR-OPS-01 | US-011, US-103 |
| Auditoria de conformidade AUD-01..14 | US-120 a US-126 |
| Histórico do cliente por token (D-041) | US-130, US-131, US-132 |
| Cadastro do painel em modal (D-054) | US-140 |
| Experiência mobile do cliente (D-056) | US-142 |
| Instalação do PWA (D-064) | US-150 a US-158 |

---

## 22. Bloqueios atuais

| Bloqueio | Histórias afetadas | Ação |
|---|---|---|
| Catálogo não validado | US-001, US-020–US-024 | Fechar com cliente |
| Taxas/horários não validados | US-002, US-032, US-033 | Fechar com cliente |
| Hospedagem/domínio indefinidos | US-100–US-104 | Decidir |
| Fotos/logo indefinidos | US-004, US-083 | Cliente |
| CI provider indefinido | US-010 | Decidir |
| WhatsApp/API indefinido | US-042 | Decidir |
| Decisões abertas de design (§14 de `07-design-system-e-experiencia.md`) | US-125, US-126 | Aprovar nav mobile, carrinho desktop, emoji e tokens de espaço/sombra; registrar em `13-decisoes-e-pendencias.md` |

---

## 23. Regras de gestão

- Uma história por PR; se crescer, divida.
- Não iniciar P1 antes de fechar P0 do mesmo fluxo.
- Não marcar como concluída sem evidência de teste.
- Mudança de escopo entra em `13-decisoes-e-pendencias.md` e ajusta este backlog.
- O backlog não é uma promessa de data; ver `11-roadmap.md`.
