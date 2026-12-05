<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'

import BaseButton from '../../components/BaseButton.vue'
import EmptyState from '../../components/EmptyState.vue'
import ErrorState from '../../components/ErrorState.vue'
import LoadingSkeleton from '../../components/LoadingSkeleton.vue'
import { WEBHOOK_EVENT_OPTIONS, normalizeWebhookEvents } from '../../features/admin/webhookEvents'
import type { WebhookFieldErrors } from '../../features/admin/webhookForm'
import { validateWebhookInput } from '../../features/admin/webhookForm'
import { useAdminWebhookStore } from '../../stores/adminWebhook'
import type { AdminWebhookInput } from '../../types/adminWebhook'
import { WEBHOOK_EVENT_KEYS } from '../../types/adminWebhook'

interface WebhookFormState extends AdminWebhookInput {
  token: string
  clearToken: boolean
}

const store = useAdminWebhookStore()
const errors = ref<WebhookFieldErrors>({ url: undefined, token: undefined })
const form = ref<WebhookFormState>({
  url: '',
  active: false,
  events: [...WEBHOOK_EVENT_KEYS],
  token: '',
  clearToken: false,
})

watch(
  () => store.settings,
  (settings) => {
    errors.value = { url: undefined, token: undefined }
    if (settings) {
      form.value = {
        url: settings.url,
        active: settings.active,
        events: normalizeWebhookEvents(settings.events),
        token: '',
        clearToken: false,
      }
    }
  },
  { immediate: true },
)

async function submit(): Promise<void> {
  errors.value = validateWebhookInput(form.value.url, form.value.active, form.value.token)
  if (errors.value.url || errors.value.token) {
    return
  }

  const input: AdminWebhookInput = {
    url: form.value.url.trim(),
    active: form.value.active,
    events: [...form.value.events],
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
        <h1>Webhook de notificações</h1>
        <p class="admin-page__lead">
          O servidor envia um POST com número e mensagem apenas para os eventos habilitados. O envio
          é assíncrono e não bloqueia o pedido. A URL e o corpo podem conter dados pessoais:
          configure apenas um destino confiável.
        </p>
      </div>
      <div class="admin-hero__meta">
        <span class="admin-hero__meta-label">Status</span>
        <strong class="admin-hero__meta-value" :class="form.active ? 'is-open' : ''">
          {{ form.active ? 'Ativo' : 'Inativo' }}
        </strong>
        <span class="admin-hero__meta-note">{{ form.events.length }} evento(s) selecionado(s)</span>
      </div>
    </header>

    <LoadingSkeleton v-if="store.state === 'loading'" label="Carregando integração" :count="2" />

    <ErrorState v-else-if="store.state === 'error'" :message="store.error" @retry="store.load" />

    <EmptyState
      v-else-if="store.state === 'success' && !store.settings"
      title="Integração indisponível"
      description="Não foi possível carregar as configurações do webhook."
    />

    <form v-else-if="store.state === 'success'" class="webhook-form" @submit.prevent="submit">
      <label class="webhook-form__check">
        <input v-model="form.active" type="checkbox" />
        Webhook ativo
      </label>

      <div class="webhook-form__field">
        <label for="webhook-url">URL do webhook</label>
        <input
          id="webhook-url"
          v-model="form.url"
          type="text"
          maxlength="2048"
          placeholder="https://integracao.exemplo.com/pedidos"
          :aria-invalid="errors.url ? 'true' : undefined"
          :aria-describedby="errors.url ? 'webhook-url-error' : undefined"
        />
        <p v-if="errors.url" id="webhook-url-error" class="webhook-form__error" role="alert">
          {{ errors.url }}
        </p>
      </div>

      <div class="webhook-form__field">
        <label for="webhook-token">Token de autenticação (opcional)</label>
        <input
          id="webhook-token"
          v-model="form.token"
          type="password"
          maxlength="512"
          autocomplete="new-password"
          :disabled="form.clearToken"
          :aria-invalid="errors.token ? 'true' : undefined"
          :aria-describedby="errors.token ? 'webhook-token-error' : undefined"
        />
        <p v-if="errors.token" id="webhook-token-error" class="webhook-form__error" role="alert">
          {{ errors.token }}
        </p>
        <p class="webhook-form__hint">
          Usado como <code>Authorization: Bearer</code> em cada envio. Se o destino não exigir
          autenticação, deixe em branco.
          <template v-if="store.settings?.tokenConfigured">
            Existe um token gravado: deixe o campo em branco para mantê-lo ou digite um novo para
            substituir.
          </template>
        </p>
        <label v-if="store.settings?.tokenConfigured" class="webhook-form__check">
          <input id="webhook-clear-token" v-model="form.clearToken" type="checkbox" />
          Remover token salvo
        </label>
      </div>

      <fieldset class="webhook-form__events">
        <legend>Eventos enviados</legend>
        <p class="webhook-form__hint">
          Selecione os momentos em que a automação deve ser avisada. O cabeçalho do POST continua
          genérico: <code>order.created</code> na criação e <code>order.updated</code> nas
          transições.
        </p>
        <label
          v-for="option in WEBHOOK_EVENT_OPTIONS"
          :key="option.key"
          class="webhook-form__check"
        >
          <input v-model="form.events" type="checkbox" :value="option.key" />
          <span>
            <strong>{{ option.label }}</strong>
            <small>{{ option.description }}</small>
          </span>
        </label>
        <p v-if="form.events.length === 0" class="webhook-form__hint" role="status">
          Nenhum evento selecionado: nenhuma notificação será enviada.
        </p>
      </fieldset>

      <p v-if="store.saveError" class="webhook-form__message" role="alert">{{ store.saveError }}</p>
      <p v-if="store.saveSuccess" class="webhook-form__message" role="status">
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

.webhook-form {
  display: grid;
  gap: 18px;
  padding: 18px;
  border: 1px solid var(--bg-border);
  border-radius: 18px;
  background: var(--bg-surface);
}

.webhook-form__check {
  display: flex;
  align-items: center;
  gap: 10px;
  min-height: 44px;
  font-weight: 700;
}

.webhook-form__field {
  display: grid;
  gap: 8px;
}

.webhook-form__field label {
  font-size: var(--font-size-caption);
  font-weight: 700;
}

.webhook-form input[type='text'],
.webhook-form input[type='password'] {
  min-height: 44px;
  padding: 10px 12px;
  border: 1px solid var(--bg-border);
  border-radius: 12px;
  background: var(--bg-input);
  color: var(--text-main);
  font: inherit;
}

.webhook-form__events {
  display: grid;
  gap: 10px;
  margin: 0;
  padding: 14px;
  border: 1px solid var(--bg-border);
  border-radius: 12px;
}

.webhook-form__events legend {
  padding: 0 6px;
  font-size: var(--font-size-h2);
  font-weight: 800;
}

.webhook-form__hint {
  margin: 0;
  color: var(--text-sub);
  font-size: var(--font-size-caption);
}

.webhook-form__events .webhook-form__check span {
  display: grid;
  gap: 2px;
}

.webhook-form__events .webhook-form__check small {
  color: var(--text-sub);
  font-size: var(--font-size-caption);
  font-weight: 400;
}

.webhook-form__error,
.webhook-form__message {
  margin: 0;
  color: var(--status-error);
  font-size: var(--font-size-caption);
}

.webhook-form__message[role='status'] {
  color: var(--status-open);
}
</style>
