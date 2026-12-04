<script setup lang="ts">
withDefaults(
  defineProps<{
    quantity: number
    productName: string
    canQuickAdd?: boolean
    size?: 'md' | 'sm'
  }>(),
  {
    canQuickAdd: true,
    size: 'md',
  },
)

const emit = defineEmits<{
  increase: []
  decrease: []
}>()
</script>

<template>
  <div
    v-if="quantity > 0"
    class="product-quantity-control"
    :class="`product-quantity-control--${size}`"
    :aria-label="`${quantity} ${quantity === 1 ? 'item' : 'itens'} de ${productName} no carrinho`"
  >
    <button
      type="button"
      class="product-quantity-control__btn"
      :aria-label="`Diminuir ${productName} no carrinho`"
      @click="emit('decrease')"
    >
      −
    </button>
    <span class="product-quantity-control__value" aria-hidden="true">{{ quantity }}</span>
    <button
      type="button"
      class="product-quantity-control__btn"
      :aria-label="
        canQuickAdd ? `Aumentar ${productName} no carrinho` : `Personalizar ${productName}`
      "
      @click="emit('increase')"
    >
      +
    </button>
  </div>
</template>

<style scoped>
.product-quantity-control {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 2px;
  border: 1px solid var(--brand-primary);
  border-radius: 999px;
  background: var(--bg-primary);
}

.product-quantity-control__btn {
  display: inline-grid;
  place-items: center;
  border: 0;
  border-radius: 999px;
  background: transparent;
  color: var(--text-main);
  font-weight: 700;
  line-height: 1;
  cursor: pointer;
}

.product-quantity-control--md .product-quantity-control__btn {
  width: 44px;
  height: 44px;
  font-size: 20px;
}

.product-quantity-control--sm .product-quantity-control__btn {
  width: 36px;
  height: 36px;
  font-size: 18px;
}

.product-quantity-control__btn:hover {
  background: var(--bg-input);
  color: var(--brand-primary);
}

.product-quantity-control__btn:focus-visible {
  outline: 2px solid var(--brand-primary);
  outline-offset: 1px;
}

.product-quantity-control__value {
  min-width: 24px;
  color: var(--brand-primary);
  font-size: var(--font-size-caption);
  font-weight: 800;
  text-align: center;
}

.product-quantity-control--sm .product-quantity-control__value {
  min-width: 20px;
}
</style>
