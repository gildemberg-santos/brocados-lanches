<script setup lang="ts">
import { onMounted, ref } from 'vue'

import {
  dismissNotificationPermissionPrompt,
  shouldPromptNotificationPermission,
} from '../features/notifications/permissions'
import { unlockNotificationSound } from '../features/orders/notificationSound'
import { requestNotificationPermission } from '../services/push'

const visible = ref(false)
const loading = ref(false)
const message = ref('')

function refresh(): void {
  visible.value = shouldPromptNotificationPermission()
}

async function allow(): Promise<void> {
  loading.value = true
  message.value = ''
  try {
    await unlockNotificationSound()
    const permission = await requestNotificationPermission()
    if (permission === 'granted') {
      message.value = 'Permissões de notificação ativadas.'
      visible.value = false
      return
    }
    if (permission === 'denied') {
      message.value =
        'Notificações bloqueadas no navegador. Você pode liberar nas configurações do site.'
      visible.value = false
      return
    }
    if (permission === 'unsupported') {
      message.value = 'Este navegador não suporta notificações.'
      visible.value = false
      return
    }
    message.value = 'Permissão não concedida agora.'
  } catch {
    message.value = 'Não foi possível solicitar a permissão.'
  } finally {
    loading.value = false
  }
}

function dismiss(): void {
  dismissNotificationPermissionPrompt()
  visible.value = false
}

onMounted(() => {
  // Som é liberado por gesto; aqui pedimos só a permissão explícita do navegador
  // (notificações), necessária para avisos push em segundo plano.
  if (typeof window === 'undefined' || !('Notification' in window)) {
    visible.value = false
    return
  }
  refresh()
})
</script>

<template>
  <section
    v-if="visible"
    class="permission-prompt"
    role="dialog"
    aria-label="Permissões de notificação"
    aria-live="polite"
  >
    <div class="permission-prompt__content">
      <p class="permission-prompt__title">Ativar alertas</p>
      <p class="permission-prompt__message">
        Para avisar sobre novos pedidos e mudanças de status, o Brocados precisa da permissão de
        notificações do navegador. O som do alerta é liberado quando você interage com a página.
      </p>
      <p v-if="message" class="permission-prompt__feedback">{{ message }}</p>
    </div>
    <div class="permission-prompt__actions">
      <button
        type="button"
        class="btn-primary permission-prompt__button"
        :disabled="loading"
        @click="allow"
      >
        {{ loading ? 'Solicitando...' : 'Permitir notificações' }}
      </button>
      <button
        type="button"
        class="btn-ghost permission-prompt__button"
        :disabled="loading"
        @click="dismiss"
      >
        Agora não
      </button>
    </div>
  </section>
</template>

<style scoped>
.permission-prompt {
  display: grid;
  gap: 14px;
  padding: 16px;
  border: 1px solid var(--bg-border);
  border-left: 4px solid var(--brand-primary);
  border-radius: 16px;
  background: var(--bg-surface);
  color: var(--text-main);
  box-shadow: 0 16px 32px color-mix(in srgb, var(--bg-primary) 65%, transparent);
}

.permission-prompt__title {
  margin: 0 0 4px;
  color: var(--brand-primary);
  font-size: var(--font-size-caption);
  font-weight: 800;
}

.permission-prompt__message,
.permission-prompt__feedback {
  margin: 0;
  font-size: var(--font-size-caption);
  line-height: 1.5;
}

.permission-prompt__feedback {
  margin-top: 8px;
  color: var(--text-sub);
}

.permission-prompt__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.permission-prompt__button {
  min-height: 44px;
}

@media (min-width: 768px) {
  .permission-prompt {
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: end;
  }
}
</style>
