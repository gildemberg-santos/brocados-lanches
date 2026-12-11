<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'

import {
  canInstallPwaForManifest,
  dismissInstallPrompt,
  isInstallDismissed,
  isPwaInstalled,
  promptPwaInstall,
  subscribePwaInstall,
} from '../features/pwa/install'

const props = withDefaults(
  defineProps<{
    manifestHref?: '/manifest.webmanifest' | '/manifest-admin.webmanifest'
    title?: string
    description?: string
  }>(),
  {
    manifestHref: '/manifest.webmanifest',
    title: 'Instalar aplicativo',
    description:
      'Instale o Brocados no seu dispositivo para abrir mais rápido e receber alertas de pedidos.',
  },
)

const visible = ref(false)
const loading = ref(false)
const message = ref('')
let stop: (() => void) | null = null

function scopeKey(): 'public' | 'admin' {
  return props.manifestHref.includes('manifest-admin') ? 'admin' : 'public'
}

function refresh(): void {
  visible.value =
    canInstallPwaForManifest(props.manifestHref) &&
    !isInstallDismissed(scopeKey()) &&
    !isPwaInstalled()
}

async function install(): Promise<void> {
  loading.value = true
  message.value = ''
  try {
    const outcome = await promptPwaInstall()
    if (outcome === 'accepted') {
      message.value = 'Aplicativo instalado.'
      visible.value = false
      return
    }
    if (outcome === 'dismissed') {
      message.value = 'Instalação cancelada.'
    }
  } finally {
    loading.value = false
    refresh()
  }
}

function dismiss(): void {
  dismissInstallPrompt(scopeKey())
  visible.value = false
}

onMounted(() => {
  refresh()
  stop = subscribePwaInstall(refresh)
})

onBeforeUnmount(() => {
  stop?.()
  stop = null
})
</script>

<template>
  <section
    v-if="visible"
    class="pwa-install"
    role="dialog"
    aria-label="Instalar aplicativo"
    aria-live="polite"
  >
    <div class="pwa-install__content">
      <p class="pwa-install__title">{{ title }}</p>
      <p class="pwa-install__message">{{ description }}</p>
      <p v-if="message" class="pwa-install__feedback">{{ message }}</p>
    </div>
    <div class="pwa-install__actions">
      <button
        type="button"
        class="btn-primary pwa-install__button"
        :disabled="loading"
        @click="install"
      >
        {{ loading ? 'Instalando...' : 'Instalar app' }}
      </button>
      <button
        type="button"
        class="btn-ghost pwa-install__button"
        :disabled="loading"
        @click="dismiss"
      >
        Agora não
      </button>
    </div>
  </section>
</template>

<style scoped>
.pwa-install {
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

.pwa-install__title {
  margin: 0 0 4px;
  color: var(--brand-primary);
  font-size: var(--font-size-caption);
  font-weight: 800;
}

.pwa-install__message,
.pwa-install__feedback {
  margin: 0;
  font-size: var(--font-size-caption);
  line-height: 1.5;
}

.pwa-install__feedback {
  margin-top: 8px;
  color: var(--text-sub);
}

.pwa-install__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.pwa-install__button {
  min-height: 44px;
}

@media (min-width: 768px) {
  .pwa-install {
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: end;
  }
}
</style>
