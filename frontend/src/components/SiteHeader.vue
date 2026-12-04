<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { RouterLink } from 'vue-router'

import AppIcon from './AppIcon.vue'
import BrandLogo from './BrandLogo.vue'
import { useCartStore } from '../stores/cart'
import { useHealthStore } from '../stores/health'

const HEALTH_CHECK_INTERVAL_MS = 30_000

const cart = useCartStore()
const health = useHealthStore()
const isOffline = computed(() => health.state === 'offline')
let healthTimer: ReturnType<typeof setInterval> | null = null

function refreshHealth(): void {
  void health.check()
}

onMounted(() => {
  refreshHealth()
  healthTimer = setInterval(refreshHealth, HEALTH_CHECK_INTERVAL_MS)
})

onUnmounted(() => {
  if (healthTimer !== null) {
    clearInterval(healthTimer)
    healthTimer = null
  }
})
</script>

<template>
  <header class="site-header">
    <p v-if="isOffline" class="site-header__offline" role="status">
      Conexão perdida. Verifique sua conexão e tente novamente em instantes.
    </p>
    <div class="site-header__inner">
      <RouterLink class="site-header__brand" to="/" aria-label="Brocados Lanches, início">
        <BrandLogo :size="30" />
        <span class="site-header__brand-name">BROCADOS</span>
        <span class="site-header__brand-accent">LANCHES</span>
      </RouterLink>

      <nav class="site-header__nav" aria-label="Navegação principal">
        <RouterLink class="site-header__link" to="/"
          ><AppIcon name="home" /><span>Início</span></RouterLink
        >
        <RouterLink class="site-header__link" to="/cardapio"
          ><AppIcon name="menu" /><span>Cardápio</span></RouterLink
        >
        <RouterLink class="site-header__link site-header__link--orders" to="/meus-pedidos">
          <AppIcon name="orders" /><span>Pedidos</span>
        </RouterLink>
        <RouterLink
          class="site-header__link site-header__link--cart"
          to="/carrinho"
          :aria-label="cart.count > 0 ? `Carrinho, ${cart.count} itens` : 'Carrinho'"
        >
          <span class="site-header__cart-icon">
            <AppIcon name="cart" />
            <span v-if="cart.count > 0" class="site-header__badge" aria-hidden="true">
              {{ cart.count }}
            </span>
          </span>
          <span>Carrinho</span>
        </RouterLink>
      </nav>
    </div>
  </header>
</template>

<style scoped>
.site-header {
  position: sticky;
  top: 0;
  z-index: 40;
  padding-top: env(safe-area-inset-top);
  border-bottom: 1px solid var(--bg-border);
  background: var(--bg-primary);
}

.site-header__offline {
  margin: 0;
  padding: 8px 16px;
  border-bottom: 1px solid var(--bg-border);
  background: var(--bg-surface);
  color: var(--status-error);
  font-size: var(--font-size-caption);
  text-align: center;
}

.site-header__inner {
  display: flex;
  width: min(1120px, 100%);
  min-height: 64px;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin: 0 auto;
  padding: 8px 16px;
}

.site-header__brand {
  display: inline-flex;
  min-height: 44px;
  align-items: center;
  gap: 6px;
  color: var(--brand-primary);
  text-decoration: none;
}

.site-header__brand-name {
  font-family: var(--font-display);
  font-size: 28px;
  line-height: var(--line-height-display);
  letter-spacing: 0.04em;
}

.site-header__brand-accent {
  color: var(--text-main);
  font-size: var(--font-size-caption);
  font-weight: 800;
  letter-spacing: 0.16em;
}

.site-header__nav {
  display: flex;
  align-items: center;
  gap: 4px;
}

.site-header__link {
  display: inline-flex;
  min-height: 44px;
  align-items: center;
  gap: 6px;
  padding: 8px 12px;
  border-radius: 999px;
  color: var(--text-sub);
  font-weight: 700;
  text-decoration: none;
}

.site-header__link:hover,
.site-header__link.router-link-active {
  color: var(--text-main);
}

.site-header__cart-icon {
  position: relative;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.site-header__badge {
  position: absolute;
  top: -8px;
  right: -10px;
  display: inline-grid;
  min-width: 18px;
  height: 18px;
  place-items: center;
  padding-inline: 4px;
  border-radius: 999px;
  background: var(--brand-primary);
  color: var(--bg-primary);
  font-size: 11px;
  font-weight: 800;
  line-height: 1;
  box-shadow: 0 0 0 2px var(--bg-surface);
}

@media (max-width: 767px) {
  .site-header__inner {
    min-height: 56px;
    padding-block: 6px;
  }

  /* No mobile a navegação principal fica na barra inferior fixa. */
  .site-header__nav {
    display: none;
  }

  .site-header__brand-name {
    font-size: 26px;
  }
}

@media (min-width: 768px) {
  .site-header__inner {
    padding-inline: 24px;
  }

  .site-header__brand-name {
    font-size: 34px;
  }
}
</style>
