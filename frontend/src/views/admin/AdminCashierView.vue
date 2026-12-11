<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'

import AdminOrderFilters from '../../components/admin/AdminOrderFilters.vue'
import ErrorState from '../../components/ErrorState.vue'
import LoadingSkeleton from '../../components/LoadingSkeleton.vue'
import PriceText from '../../components/PriceText.vue'
import { adminAuthErrorMessage } from '../../features/admin/auth'
import { defaultOrderDateFilters } from '../../features/admin-orders/dates'
import { ORDER_STATUSES, ORDER_STATUS_LABELS } from '../../features/admin-orders/orderStatus'
import { fetchAdminOrderSummary } from '../../services/adminOrders'
import { useAdminRealtimeStore } from '../../stores/adminRealtime'
import type { AdminOrderListQuery, AdminOrderSummary } from '../../types/order'

function createDefaultFilters(): AdminOrderListQuery {
  return {
    status: '',
    fulfillment: undefined,
    q: '',
    ...defaultOrderDateFilters(),
  }
}

const realtime = useAdminRealtimeStore()
const state = ref<'idle' | 'loading' | 'success' | 'error'>('idle')
const summary = ref<AdminOrderSummary | null>(null)
const filters = ref<AdminOrderListQuery>(createDefaultFilters())
const error = ref('')
let stopEvents: (() => void) | null = null

const paymentLabels: Record<string, string> = {
  cash: 'Dinheiro',
  card: 'Cartão',
  pix: 'Pix',
}

function paymentLabel(method: string): string {
  return paymentLabels[method] ?? method
}

const statusRows = computed(() => {
  const byStatus = new Map((summary.value?.byStatus ?? []).map((item) => [item.status, item]))
  return ORDER_STATUSES.map((status) => {
    const item = byStatus.get(status)
    return {
      status,
      label: ORDER_STATUS_LABELS[status],
      count: item?.count ?? 0,
      totalCents: item?.totalCents ?? 0,
    }
  })
})

const paymentRows = computed(() => summary.value?.byPaymentMethod ?? [])

function currentQuery(): Partial<AdminOrderListQuery> {
  return {
    status: filters.value.status || undefined,
    fulfillment: filters.value.fulfillment || undefined,
    q: filters.value.q || undefined,
    from: filters.value.from,
    to: filters.value.to,
  }
}

async function load(): Promise<void> {
  state.value = 'loading'
  error.value = ''
  try {
    summary.value = await fetchAdminOrderSummary(currentQuery())
    state.value = 'success'
  } catch (cause) {
    state.value = 'error'
    error.value = adminAuthErrorMessage(cause)
  }
}

/** Recarrega a totalização após eventos sem esconder os valores já exibidos. */
async function refreshFromEvent(): Promise<void> {
  if (state.value !== 'success') return
  try {
    summary.value = await fetchAdminOrderSummary(currentQuery())
  } catch {
    // Mantém o último resumo conhecido; reconexão ou filtro manual tenta de novo.
  }
}

function applyFilters(next: Partial<AdminOrderListQuery>): void {
  filters.value = {
    ...filters.value,
    status: next.status ?? '',
    fulfillment: next.fulfillment,
    q: next.q ?? '',
    from: next.from,
    to: next.to,
  }
  void load()
}

onMounted(() => {
  void load()
  stopEvents = realtime.onEvent((event) => {
    if (
      event.type === 'order.created' ||
      event.type === 'order.updated' ||
      event.type === 'order.deleted'
    ) {
      void refreshFromEvent()
    }
  })
})

onUnmounted(() => {
  stopEvents?.()
  stopEvents = null
})
</script>

<template>
  <main class="admin-page">
    <header class="admin-hero">
      <div>
        <p class="admin-page__kicker">Painel administrativo</p>
        <h1>Caixa</h1>
        <p class="admin-page__lead">
          Veja a totalização dos pedidos por período, status e forma de entrega.
        </p>
      </div>
      <div class="admin-hero__meta">
        <span class="admin-hero__meta-label">Pedidos no filtro</span>
        <strong class="admin-hero__meta-value">{{ summary?.orderCount ?? 0 }}</strong>
        <span class="admin-hero__meta-note">Valores calculados no servidor</span>
      </div>
    </header>

    <section class="admin-panel">
      <div class="admin-section-head">
        <div>
          <p class="admin-section__eyebrow">Filtro</p>
          <h2>Período e recorte</h2>
        </div>
        <span class="admin-badge" role="status">Totalização</span>
      </div>
      <AdminOrderFilters :filters="filters" @apply="applyFilters" />
    </section>

    <LoadingSkeleton v-if="state === 'loading'" label="Carregando caixa" :count="4" />

    <ErrorState v-else-if="state === 'error'" :message="error" @retry="load" />

    <template v-else-if="summary">
      <section class="cashier-cards" aria-label="Totais do caixa">
        <article class="cashier-card cashier-card--primary">
          <p class="cashier-card__label">Valor total</p>
          <p class="cashier-card__value"><PriceText :value-cents="summary.totalCents" /></p>
          <p class="cashier-card__note">Soma dos pedidos filtrados</p>
        </article>
        <article class="cashier-card">
          <p class="cashier-card__label">Pedidos</p>
          <p class="cashier-card__value">{{ summary.orderCount }}</p>
          <p class="cashier-card__note">Quantidade no recorte</p>
        </article>
        <article class="cashier-card">
          <p class="cashier-card__label">Subtotal dos itens</p>
          <p class="cashier-card__value"><PriceText :value-cents="summary.subtotalCents" /></p>
          <p class="cashier-card__note">Sem taxas</p>
        </article>
        <article class="cashier-card">
          <p class="cashier-card__label">Taxas de entrega</p>
          <p class="cashier-card__value"><PriceText :value-cents="summary.deliveryFeeCents" /></p>
          <p class="cashier-card__note">Entrega no período</p>
        </article>
        <article class="cashier-card">
          <p class="cashier-card__label">Taxas de cartão</p>
          <p class="cashier-card__value"><PriceText :value-cents="summary.cardFeeCents" /></p>
          <p class="cashier-card__note">Acréscimo aplicado</p>
        </article>
      </section>

      <div class="cashier-grid">
        <section class="admin-panel">
          <div class="admin-section-head">
            <div>
              <p class="admin-section__eyebrow">Status</p>
              <h2>Total por status</h2>
            </div>
          </div>
          <ul class="cashier-list">
            <li v-for="row in statusRows" :key="row.status" class="cashier-list__item">
              <span class="cashier-list__name">{{ row.label }}</span>
              <span class="cashier-list__count">{{ row.count }}</span>
              <span class="cashier-list__total"><PriceText :value-cents="row.totalCents" /></span>
            </li>
          </ul>
        </section>

        <section class="admin-panel">
          <div class="admin-section-head">
            <div>
              <p class="admin-section__eyebrow">Pagamento</p>
              <h2>Total por forma de pagamento</h2>
            </div>
          </div>
          <p v-if="paymentRows.length === 0" class="cashier-empty">Nenhum pedido no filtro.</p>
          <ul v-else class="cashier-list">
            <li v-for="row in paymentRows" :key="row.method" class="cashier-list__item">
              <span class="cashier-list__name">{{ paymentLabel(row.method) }}</span>
              <span class="cashier-list__count">{{ row.count }}</span>
              <span class="cashier-list__total"><PriceText :value-cents="row.totalCents" /></span>
            </li>
          </ul>
        </section>
      </div>
    </template>
  </main>
</template>

<style scoped>
.cashier-cards {
  display: grid;
  gap: 12px;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
}

.cashier-card {
  padding: 18px;
  border: 1px solid var(--bg-border);
  border-radius: 18px;
  background: var(--bg-surface);
}

.cashier-card--primary {
  border-color: color-mix(in srgb, var(--brand-primary) 35%, var(--bg-border));
}

.cashier-card__label {
  margin: 0;
  color: var(--text-sub);
  font-size: var(--font-size-caption);
  font-weight: 800;
  text-transform: uppercase;
  letter-spacing: 0.04em;
}

.cashier-card__value {
  margin: 8px 0 0;
  color: var(--text-main);
  font-size: clamp(1.5rem, 4vw, 2rem);
  font-weight: 800;
  line-height: 1.1;
}

.cashier-card__note {
  margin: 8px 0 0;
  color: var(--text-sub);
  font-size: var(--font-size-caption);
}

.cashier-grid {
  display: grid;
  gap: 16px;
}

.cashier-list {
  display: grid;
  gap: 0;
  margin: 0;
  padding: 0;
  list-style: none;
}

.cashier-list__item {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto auto;
  gap: 12px;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid var(--bg-border);
}

.cashier-list__item:last-child {
  border-bottom: 0;
  padding-bottom: 0;
}

.cashier-list__name {
  color: var(--text-main);
  font-weight: 700;
}

.cashier-list__count,
.cashier-list__total {
  color: var(--text-sub);
  font-variant-numeric: tabular-nums;
}

.cashier-list__total {
  min-width: 96px;
  text-align: right;
  color: var(--text-main);
  font-weight: 700;
}

.cashier-empty {
  margin: 0;
  color: var(--text-sub);
}

@media (min-width: 900px) {
  .cashier-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
