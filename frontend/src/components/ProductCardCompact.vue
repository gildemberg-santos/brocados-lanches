<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink, useRouter } from 'vue-router'

import { useCartStore } from '../stores/cart'
import type { MenuProduct } from '../types/catalog'
import PriceText from './PriceText.vue'
import ProductImage from './ProductImage.vue'
import ProductQuantityControl from './ProductQuantityControl.vue'

const props = defineProps<{
  product: MenuProduct
}>()

const cart = useCartStore()
const router = useRouter()

const productLines = computed(() =>
  cart.items.filter((item) => item.productId === props.product.id),
)

const quantityInCart = computed(() =>
  productLines.value.reduce((total, item) => total + item.quantity, 0),
)

const canQuickAdd = computed(
  () =>
    props.product.available &&
    props.product.optionGroups.every((group) => group.minSelections === 0),
)

function increase(): void {
  if (!props.product.available) return
  if (canQuickAdd.value) {
    cart.add(props.product, {}, [], '', 1)
    return
  }
  void router.push({ name: 'product', params: { slug: props.product.slug } })
}

function decrease(): void {
  const target = productLines.value[productLines.value.length - 1]
  if (!target) return
  cart.decrease(target.key)
}
</script>

<template>
  <article
    class="product-card-compact"
    :class="{
      'product-card-compact--sold-out': !product.available,
      'product-card-compact--in-cart': quantityInCart > 0,
    }"
  >
    <RouterLink
      class="product-card-compact__link"
      :to="{ name: 'product', params: { slug: product.slug } }"
    >
      <span class="product-card-compact__media">
        <ProductImage
          :src="product.imageUrl"
          :alt="product.imageAlt.length > 0 ? product.imageAlt : product.name"
          :width="160"
          :height="160"
        />
      </span>
      <span class="product-card-compact__content">
        <strong>{{ product.name }}</strong>
        <span class="product-card-compact__description">{{ product.description }}</span>
        <span class="product-card-compact__footer">
          <PriceText :value-cents="product.priceCents" />
          <span v-if="!product.available" class="product-card-compact__badge">Esgotado</span>
        </span>
      </span>
    </RouterLink>

    <ProductQuantityControl
      v-if="quantityInCart > 0"
      class="product-card-compact__qty"
      :quantity="quantityInCart"
      :product-name="product.name"
      :can-quick-add="canQuickAdd"
      size="sm"
      @increase="increase"
      @decrease="decrease"
    />
  </article>
</template>

<style scoped>
.product-card-compact {
  display: flex;
  min-width: 0;
  align-items: stretch;
  overflow: hidden;
  border: 1px solid var(--bg-border);
  border-radius: 16px;
  background: var(--bg-surface);
  transition: border-color 180ms ease;
}

.product-card-compact:hover,
.product-card-compact--in-cart {
  border-color: var(--brand-primary);
}

.product-card-compact__link {
  display: flex;
  min-width: 0;
  flex: 1;
  align-items: center;
  gap: 12px;
  padding: 10px;
  color: inherit;
  text-decoration: none;
}

.product-card-compact__media {
  width: 76px;
  height: 76px;
  flex: 0 0 auto;
  overflow: hidden;
  border-radius: 12px;
}

.product-card-compact__content {
  display: grid;
  min-width: 0;
  gap: 3px;
}

.product-card-compact strong {
  overflow: hidden;
  font-size: var(--font-size-body);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.product-card-compact__description {
  display: -webkit-box;
  overflow: hidden;
  color: var(--text-sub);
  font-size: var(--font-size-caption);
  line-height: 1.4;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 1;
}

.product-card-compact__footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
}

.product-card-compact__badge {
  color: var(--status-error);
  font-size: var(--font-size-caption);
  font-weight: 700;
}

.product-card-compact__qty {
  flex: 0 0 auto;
  align-self: center;
  margin-right: 10px;
}

.product-card-compact--sold-out .product-card-compact__link {
  opacity: 0.7;
}

@media (prefers-reduced-motion: reduce) {
  .product-card-compact {
    transition: none;
  }
}
</style>
