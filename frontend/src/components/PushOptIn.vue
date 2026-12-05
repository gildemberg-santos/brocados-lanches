<script setup lang="ts">
import { onMounted, ref } from 'vue'

import {
  fetchPushPublicKey,
  removeAdminPushSubscription,
  removePublicPushSubscription,
  saveAdminPushSubscription,
  savePublicPushSubscription,
  subscribeBrowserPush,
  supportsPush,
  unsubscribeBrowserPush,
} from '../services/push'

const props = withDefaults(
  defineProps<{
    mode: 'admin' | 'public'
    accessToken?: string
    label?: string
  }>(),
  {
    accessToken: '',
    label: 'Ativar notificações',
  },
)

const supported = ref(false)
const enabled = ref(false)
const loading = ref(false)
const message = ref('')
const ready = ref(false)

async function refresh(): Promise<void> {
  supported.value = supportsPush()
  if (!supported.value) {
    ready.value = true
    return
  }
  try {
    const registration = await navigator.serviceWorker.ready
    const subscription = await registration.pushManager.getSubscription()
    enabled.value = Boolean(subscription)
  } catch {
    enabled.value = false
  } finally {
    ready.value = true
  }
}

async function enable(): Promise<void> {
  loading.value = true
  message.value = ''
  try {
    const key = await fetchPushPublicKey()
    if (!key.enabled || !key.publicKey) {
      message.value = 'Notificações não configuradas no servidor.'
      return
    }
    const payload = await subscribeBrowserPush(key.publicKey)
    if (!payload) {
      message.value = 'Permissão de notificação não concedida.'
      await refresh()
      return
    }
    if (props.mode === 'admin') {
      await saveAdminPushSubscription(payload)
    } else {
      if (!props.accessToken) {
        message.value = 'Não foi possível vincular este dispositivo ao pedido.'
        return
      }
      await savePublicPushSubscription(props.accessToken, payload)
    }
    enabled.value = true
    message.value = 'Notificações ativadas neste dispositivo.'
  } catch {
    message.value = 'Não foi possível ativar as notificações.'
  } finally {
    loading.value = false
  }
}

async function disable(): Promise<void> {
  loading.value = true
  message.value = ''
  try {
    const payload = await unsubscribeBrowserPush()
    if (payload) {
      if (props.mode === 'admin') {
        await removeAdminPushSubscription(payload)
      } else if (props.accessToken) {
        await removePublicPushSubscription(props.accessToken, payload)
      }
    }
    enabled.value = false
    message.value = 'Notificações desativadas neste dispositivo.'
  } catch {
    message.value = 'Não foi possível desativar as notificações.'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  void refresh()
})
</script>

<template>
  <div v-if="ready && supported" class="push-opt-in">
    <button
      type="button"
      class="btn-ghost push-opt-in__button"
      :disabled="loading"
      @click="enabled ? disable() : enable()"
    >
      {{ loading ? 'Aguarde...' : enabled ? 'Desativar notificações' : label }}
    </button>
    <p v-if="message" class="push-opt-in__message" role="status" aria-live="polite">
      {{ message }}
    </p>
  </div>
</template>

<style scoped>
.push-opt-in {
  display: grid;
  gap: 8px;
}
.push-opt-in__button {
  justify-self: start;
}
.push-opt-in__message {
  margin: 0;
  color: var(--text-sub);
  font-size: 0.85rem;
}
</style>
