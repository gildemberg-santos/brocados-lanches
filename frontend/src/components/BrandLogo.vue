<script setup lang="ts">
withDefaults(defineProps<{ size?: number }>(), { size: 32 })
</script>

<template>
  <svg
    class="brand-logo neon-burger-glow"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.8"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <!-- Pão superior -->
    <path d="M5 10.2V8.8C5 6.15 7.15 4 9.8 4h4.4C16.85 4 19 6.15 19 8.8v1.4Z" />
    <!-- Alface ondulada -->
    <path
      d="M3.2 12.6c1.1 0 1.1-1.3 2.2-1.3s1.1 1.3 2.2 1.3 1.1-1.3 2.2-1.3 1.1 1.3 2.2 1.3 1.1-1.3 2.2-1.3 1.1 1.3 2.2 1.3 1.1-1.3 2.2-1.3 1.1 1.3 2.2 1.3"
    />
    <!-- Carne + queijo derretido -->
    <path d="M5.2 14.6h13.6a1.2 1.2 0 0 1 0 2.4h-2.5l-1.3 1.5-1.3-1.5H5.2a1.2 1.2 0 0 1 0-2.4Z" />
    <!-- Pão inferior -->
    <path d="M5 18.8h14v.4A2.8 2.8 0 0 1 16.2 22H7.8A2.8 2.8 0 0 1 5 19.2v-.4Z" />
  </svg>
</template>

<style scoped>
.brand-logo {
  display: block;
  flex-shrink: 0;
  color: var(--brand-neon);
}

.neon-burger-glow {
  filter: drop-shadow(0 0 10px var(--brand-neon));
}
</style>
