<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'

import ErrorState from '../../components/ErrorState.vue'
import LoadingSkeleton from '../../components/LoadingSkeleton.vue'
import BaseButton from '../../components/BaseButton.vue'
import PriceText from '../../components/PriceText.vue'
import OrderStatusActions from '../../components/admin/OrderStatusActions.vue'
import OrderStatusBadge from '../../components/admin/OrderStatusBadge.vue'
import { formatOrderDateTime } from '../../features/admin-orders/format'
import {
  FULFILLMENT_LABELS,
  ORDER_STATUS_LABELS,
  isOrderStatus,
} from '../../features/admin-orders/orderStatus'
import { useAdminOrdersStore } from '../../stores/adminOrders'
import { useAdminRealtimeStore } from '../../stores/adminRealtime'
import type { AdminOrderStatusRequest, PaymentMethod } from '../../types/order'

const PAYMENT_LABELS: Record<PaymentMethod, string> = {
  cash: 'Dinheiro',
  card: 'Cartão',
  pix: 'Pix',
}

const route = useRoute()
const store = useAdminOrdersStore()
const realtime = useAdminRealtimeStore()
const orderId = computed(() => String(route.params.id ?? ''))
const order = computed(() => store.detail)
let stopEvents: (() => void) | null = null

function statusLabelFor(status: string): string {
  return isOrderStatus(status) ? ORDER_STATUS_LABELS[status] : status
}

const statusLabel = computed(() => statusLabelFor(order.value?.status ?? ''))

async function changeStatus(request: AdminOrderStatusRequest): Promise<void> {
  const previousStatus = order.value?.status ?? ''
  if (await store.changeStatus(orderId.value, request)) {
    const next = order.value
    if (next && next.status !== previousStatus) {
      realtime.announce({
        type: 'order.updated',
        orderId: next.id,
        orderNumber: next.orderNumber,
        status: next.status,
        createdAt: next.createdAt,
        updatedAt: next.updatedAt,
      })
    }
  }
}

async function printOrder(): Promise<void> {
  const current = order.value
  if (!current) return
  await store.printOrder(current.id)
}

function load(): void {
  void store.loadDetail(orderId.value, true)
}

onMounted(() => {
  if (!order.value || order.value.id !== orderId.value) {
    void store.loadDetail(orderId.value)
  }
  stopEvents = realtime.onEvent((event) => {
    if (
      (event.type === 'order.created' || event.type === 'order.updated') &&
      event.orderId === orderId.value
    ) {
      void store.refreshDetailFromEvent(orderId.value)
    }
  })
})

onUnmounted(() => {
  stopEvents?.()
  stopEvents = null
})

watch(orderId, (next) => {
  store.resetDetail()
  void store.loadDetail(next)
})
</script>

<template>
  <main class="admin-page">
    <RouterLink class="admin-page__back" :to="{ name: 'admin-orders' }">
      ← Voltar à fila
    </RouterLink>

    <LoadingSkeleton v-if="store.detailState === 'loading'" label="Carregando pedido" :count="3" />

    <ErrorState
      v-else-if="store.detailState === 'error'"
      :message="store.detailError"
      @retry="load"
    />

    <template v-else-if="order">
      <header class="admin-hero">
        <div>
          <p class="admin-page__kicker">Painel administrativo</p>
          <div class="admin-page__head">
            <h1>Pedido #{{ order.orderNumber }}</h1>
            <OrderStatusBadge :status="order.status" />
          </div>
          <p class="admin-page__lead">
            {{ FULFILLMENT_LABELS[order.fulfillment] }} · realizado em
            {{ formatOrderDateTime(order.createdAt) }} · {{ statusLabel }}
          </p>
        </div>
        <div class="admin-hero__meta">
          <span class="admin-hero__meta-label">Total do pedido</span>
          <strong class="admin-hero__meta-value"
            ><PriceText :value-cents="order.totalCents"
          /></strong>
          <span class="admin-hero__meta-note">
            {{
              realtime.connectionStatus === 'connected'
                ? 'Status ao vivo'
                : 'Reconectando em tempo real'
            }}
          </span>
        </div>
      </header>

      <p v-if="store.actionSuccess" class="admin-feedback admin-page__success" role="status">
        {{ store.actionSuccess }}
      </p>
      <p
        v-if="store.actionError"
        class="admin-feedback admin-feedback--error admin-page__error"
        role="alert"
      >
        {{ store.actionError }}
      </p>

      <OrderStatusActions
        :status="order.status"
        :fulfillment="order.fulfillment"
        :loading="store.actionLoading"
        @change="changeStatus"
      />

      <section class="admin-page__section" aria-labelledby="order-print-title">
        <h2 id="order-print-title">Impressão</h2>
        <p class="admin-page__hint">
          Reenvia o pedido já gravado para a impressora da loja. A impressão automática acontece na
          criação; use este botão apenas quando precisar de uma segunda via.
        </p>
        <BaseButton
          type="button"
          variant="secondary"
          :loading="store.printLoading"
          :disabled="store.printLoading"
          @click="printOrder"
        >
          Imprimir pedido
        </BaseButton>
      </section>

      <section class="admin-page__section" aria-labelledby="order-customer-title">
        <h2 id="order-customer-title">Cliente e entrega</h2>
        <dl class="detail-list">
          <div>
            <dt>Realizado em</dt>
            <dd>
              <time :datetime="order.createdAt">{{ formatOrderDateTime(order.createdAt) }}</time>
            </dd>
          </div>
          <div>
            <dt>Nome</dt>
            <dd>{{ order.customer.name }}</dd>
          </div>
          <div>
            <dt>Telefone</dt>
            <dd>{{ order.customer.phone }}</dd>
          </div>
          <div v-if="order.zone">
            <dt>Zona</dt>
            <dd>{{ order.zone.name }}</dd>
          </div>
          <div v-if="order.address">
            <dt>Endereço</dt>
            <dd>
              {{ order.address.street }}, {{ order.address.number }}
              <template v-if="order.address.complement"> — {{ order.address.complement }}</template>
              — {{ order.address.district }}, {{ order.address.city }}/{{ order.address.state }} —
              CEP {{ order.address.zipCode }}
            </dd>
          </div>
          <div>
            <dt>Pagamento</dt>
            <dd>
              {{ PAYMENT_LABELS[order.payment.method] }}
              <template v-if="order.payment.changeForCents">
                · troco para <PriceText :value-cents="order.payment.changeForCents" />
              </template>
            </dd>
          </div>
          <div v-if="order.note">
            <dt>Observação</dt>
            <dd>{{ order.note }}</dd>
          </div>
        </dl>
      </section>

      <section
        v-if="order.customerProfile"
        class="admin-page__section"
        aria-labelledby="order-profile-title"
      >
        <h2 id="order-profile-title">Cliente recorrente</h2>
        <p v-if="order.customerProfile.optedOut" class="admin-page__hint">
          Perfil desativado por solicitação do cliente; apenas o pedido permanece registrado.
        </p>
        <dl v-else class="detail-list">
          <div>
            <dt>Pedidos com este telefone</dt>
            <dd>{{ order.customerProfile.orderCount }}</dd>
          </div>
          <div v-if="order.customerProfile.lastOrderAt">
            <dt>Último pedido</dt>
            <dd>{{ formatOrderDateTime(order.customerProfile.lastOrderAt) }}</dd>
          </div>
          <div v-if="order.customerProfile.address">
            <dt>Último endereço</dt>
            <dd>
              {{ order.customerProfile.address.street }},
              {{ order.customerProfile.address.number }} —
              {{ order.customerProfile.address.district }},
              {{ order.customerProfile.address.city }}/{{ order.customerProfile.address.state }}
            </dd>
          </div>
          <div v-if="order.customerProfile.zoneName">
            <dt>Última zona</dt>
            <dd>{{ order.customerProfile.zoneName }}</dd>
          </div>
          <div v-if="order.customerProfile.fulfillment">
            <dt>Recebimento</dt>
            <dd>{{ FULFILLMENT_LABELS[order.customerProfile.fulfillment] }}</dd>
          </div>
          <div v-if="order.customerProfile.paymentMethod">
            <dt>Pagamento</dt>
            <dd>{{ PAYMENT_LABELS[order.customerProfile.paymentMethod] }}</dd>
          </div>
          <div v-if="order.customerProfile.retainedUntil">
            <dt>Perfil mantido até</dt>
            <dd>{{ formatOrderDateTime(order.customerProfile.retainedUntil) }}</dd>
          </div>
        </dl>
      </section>

      <section class="admin-page__section" aria-labelledby="order-items-title">
        <h2 id="order-items-title">Itens</h2>
        <ul class="detail-items">
          <li v-for="(item, index) in order.items" :key="`${item.productId}-${index}`">
            <strong>{{ item.quantity }}× {{ item.name }}</strong>
            <span>{{
              item.options.map((option) => option.name).join(', ') || 'Sem adicionais'
            }}</span>
            <span v-if="item.note">Obs.: {{ item.note }}</span>
            <span><PriceText :value-cents="item.lineTotalCents" /></span>
          </li>
        </ul>
        <dl class="detail-totals">
          <div>
            <dt>Subtotal</dt>
            <dd><PriceText :value-cents="order.subtotalCents" /></dd>
          </div>
          <div>
            <dt>Taxa de entrega</dt>
            <dd><PriceText :value-cents="order.deliveryFeeCents" /></dd>
          </div>
          <div class="detail-totals__final">
            <dt>Total</dt>
            <dd><PriceText :value-cents="order.totalCents" /></dd>
          </div>
        </dl>
      </section>

      <section class="admin-page__section" aria-labelledby="order-history-title">
        <h2 id="order-history-title">Histórico de status</h2>
        <ol class="detail-history">
          <li v-for="(change, index) in order.statusHistory" :key="`${change.at}-${index}`">
            <span>{{ statusLabelFor(change.status) }}</span>
            <time :datetime="change.at">{{ formatOrderDateTime(change.at) }}</time>
          </li>
        </ol>
      </section>

      <RouterLink
        class="admin-page__back"
        :to="{ name: 'order', params: { publicId: order.publicId } }"
      >
        Ver acompanhamento público
      </RouterLink>
    </template>
  </main>
</template>

<style scoped>
.admin-page {
  display: grid;
  gap: 16px;
}

.admin-page__back {
  display: inline-flex;
  width: fit-content;
  min-height: 44px;
  align-items: center;
  color: var(--brand-primary);
  font-size: var(--font-size-caption);
  font-weight: 800;
  text-decoration: none;
}

.admin-page__head {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 12px;
}

.admin-page__head h1 {
  margin: 8px 0 0;
}

.admin-hero__meta-value :deep(.price-text) {
  color: var(--text-main);
  font-family: var(--font-display);
  font-size: var(--font-size-h1);
  font-weight: 400;
  line-height: 1.1;
}

.admin-page__hint {
  margin: 0;
  color: var(--text-sub);
  font-size: var(--font-size-caption);
  line-height: 1.5;
}

.admin-page__section {
  display: grid;
  gap: 12px;
  padding: 20px;
  border: 1px solid var(--bg-border);
  border-radius: 18px;
  background: var(--bg-surface);
}

.admin-page__section h2 {
  margin: 0;
  font-size: var(--font-size-h2);
}

.detail-list,
.detail-totals {
  display: grid;
  gap: 8px;
  margin: 0;
}

.detail-list div,
.detail-totals div {
  display: flex;
  justify-content: space-between;
  gap: 12px;
}

.detail-list dt,
.detail-list dd,
.detail-totals dt,
.detail-totals dd {
  margin: 0;
  font-size: var(--font-size-caption);
}

.detail-list dt,
.detail-totals dt {
  color: var(--text-sub);
  flex: 0 0 auto;
}

.detail-list dd {
  text-align: right;
}

.detail-items {
  display: grid;
  gap: 10px;
  margin: 0;
  padding: 0;
  list-style: none;
}

.detail-items li {
  display: grid;
  gap: 4px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--bg-border);
  font-size: var(--font-size-caption);
}

.detail-items span {
  color: var(--text-sub);
}

.detail-totals__final {
  padding-top: 10px;
  border-top: 1px solid var(--bg-border);
  font-weight: 800;
}

.detail-history {
  display: grid;
  gap: 8px;
  margin: 0;
  padding-left: 18px;
  font-size: var(--font-size-caption);
}

.detail-history li {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  gap: 8px;
}

.detail-history time {
  color: var(--text-sub);
}
</style>
