<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'

import BaseButton from '../../components/BaseButton.vue'
import EmptyState from '../../components/EmptyState.vue'
import ErrorState from '../../components/ErrorState.vue'
import LoadingSkeleton from '../../components/LoadingSkeleton.vue'
import type { PrintFieldErrors } from '../../features/admin/printForm'
import { validatePrintInput } from '../../features/admin/printForm'
import { useAdminPrintStore } from '../../stores/adminPrint'
import type { AdminPrintInput } from '../../types/adminPrint'

interface PrintFormState {
  url: string
  active: boolean
  token: string
  clearToken: boolean
}

const store = useAdminPrintStore()
const errors = ref<PrintFieldErrors>({ url: undefined, token: undefined })
const form = ref<PrintFormState>({ url: '', active: false, token: '', clearToken: false })

watch(
  () => store.settings,
  (settings) => {
    errors.value = { url: undefined, token: undefined }
    if (settings) {
      form.value = {
        url: settings.url,
        active: settings.active,
        token: '',
        clearToken: false,
      }
    }
  },
  { immediate: true },
)

async function submit(): Promise<void> {
  errors.value = validatePrintInput(form.value.url, form.value.active, form.value.token)
  if (errors.value.url || errors.value.token) {
    return
  }

  const input: AdminPrintInput = {
    url: form.value.url.trim(),
    active: form.value.active,
  }
  // O segredo nunca volta da API: campo vazio preserva o token atual e o
  // formulário só envia `token` quando o operador digita um valor novo.
  if (form.value.clearToken) {
    input.clearToken = true
  } else if (form.value.token.trim()) {
    input.token = form.value.token.trim()
  }
  await store.save(input)
}

onMounted(() => {
  if (store.state === 'idle') {
    void store.load()
  }
})
</script>

<template>
  <main class="admin-page">
    <header class="admin-hero">
      <div>
        <p class="admin-page__kicker">Painel administrativo · Integrações</p>
        <h1>Impressão de pedidos</h1>
        <p class="admin-page__lead">
          Ao gravar um pedido, o servidor envia o conteúdo para a extensão local de impressão. O
          envio automático é assíncrono e não bloqueia o pedido; o operador também pode reimprimir
          pelo detalhe do pedido. O conteúdo inclui dados do cliente: use apenas a impressora da
          loja.
        </p>
      </div>
      <div class="admin-hero__meta">
        <span class="admin-hero__meta-label">Status</span>
        <strong class="admin-hero__meta-value" :class="form.active ? 'is-open' : ''">
          {{ form.active ? 'Ativo' : 'Inativo' }}
        </strong>
        <span class="admin-hero__meta-note">{{
          form.url ? 'Endpoint configurado' : 'Sem endpoint'
        }}</span>
      </div>
    </header>

    <LoadingSkeleton v-if="store.state === 'loading'" label="Carregando integração" :count="2" />

    <ErrorState v-else-if="store.state === 'error'" :message="store.error" @retry="store.load" />

    <EmptyState
      v-else-if="store.state === 'success' && !store.settings"
      title="Integração indisponível"
      description="Não foi possível carregar as configurações de impressão."
    />

    <form v-else-if="store.state === 'success'" class="print-form" @submit.prevent="submit">
      <label class="print-form__check">
        <input v-model="form.active" type="checkbox" />
        Imprimir pedidos automaticamente
      </label>

      <div class="print-form__field">
        <label for="print-url">URL do serviço de impressão</label>
        <input
          id="print-url"
          v-model="form.url"
          type="text"
          maxlength="2048"
          placeholder="http://127.0.0.1:9100/print"
          :aria-invalid="errors.url ? 'true' : undefined"
          :aria-describedby="errors.url ? 'print-url-error' : undefined"
        />
        <p v-if="errors.url" id="print-url-error" class="print-form__error" role="alert">
          {{ errors.url }}
        </p>
        <p class="print-form__hint">
          Endereço da extensão que conversa com a impressora. O servidor envia o campo
          <code>content</code> em <code>POST /print</code> e considera sucesso qualquer resposta
          <code>2xx</code>.
        </p>
      </div>

      <div class="print-form__field">
        <label for="print-token">Token de autenticação (opcional)</label>
        <input
          id="print-token"
          v-model="form.token"
          type="password"
          maxlength="512"
          autocomplete="new-password"
          :disabled="form.clearToken"
          :aria-invalid="errors.token ? 'true' : undefined"
          :aria-describedby="errors.token ? 'print-token-error' : undefined"
        />
        <p v-if="errors.token" id="print-token-error" class="print-form__error" role="alert">
          {{ errors.token }}
        </p>
        <p class="print-form__hint">
          Usado como <code>Authorization: Bearer</code> em cada envio. Se a extensão não exigir
          autenticação, deixe em branco.
          <template v-if="store.settings?.tokenConfigured">
            Existe um token gravado: deixe o campo em branco para mantê-lo ou digite um novo para
            substituir.
          </template>
        </p>
        <label v-if="store.settings?.tokenConfigured" class="print-form__check">
          <input id="print-clear-token" v-model="form.clearToken" type="checkbox" />
          Remover token salvo
        </label>
      </div>

      <p v-if="store.saveError" class="print-form__message" role="alert">{{ store.saveError }}</p>
      <p v-if="store.saveSuccess" class="print-form__message" role="status">
        {{ store.saveSuccess }}
      </p>

      <BaseButton type="submit" :loading="store.saving" :disabled="store.saving">Salvar</BaseButton>
    </form>
  </main>
</template>

<style scoped>
.admin-hero__meta-value.is-open {
  color: var(--status-open);
}

.print-form {
  display: grid;
  gap: 18px;
  padding: 18px;
  border: 1px solid var(--bg-border);
  border-radius: 18px;
  background: var(--bg-surface);
}

.print-form__check {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  font-weight: 700;
}

.print-form__field {
  display: grid;
  gap: 8px;
}

.print-form__field label {
  font-size: var(--font-size-caption);
  font-weight: 700;
}

.print-form input[type='text'],
.print-form input[type='password'] {
  width: 100%;
  min-height: 44px;
  padding: 10px 12px;
  border: 1px solid var(--bg-border);
  border-radius: 12px;
  background: var(--bg-input);
  color: var(--text-main);
  font-family: var(--font-sans);
  font-size: var(--font-size-body);
}

.print-form__hint {
  margin: 0;
  color: var(--text-sub);
  font-size: var(--font-size-caption);
  line-height: 1.5;
}

.print-form__error,
.print-form__message {
  margin: 0;
  color: var(--status-error);
  font-size: var(--font-size-caption);
}

.print-form__message[role='status'] {
  color: var(--status-open);
}
</style>
