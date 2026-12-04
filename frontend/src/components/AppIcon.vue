<script setup lang="ts">
withDefaults(defineProps<{ name: string; size?: number }>(), { size: 20 })
</script>

<template>
  <svg
    class="app-icon"
    :width="size"
    :height="size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <g v-if="name === 'home'">
      <path d="M3 10.5 12 3l9 7.5V21a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1Z" />
    </g>
    <g v-else-if="name === 'menu'">
      <path d="M4 3h16v18l-2-1-2 1-2-1-2 1-2-1-2 1Z" />
      <path d="M9 8h6M9 12h6M9 16h4" />
    </g>
    <g v-else-if="name === 'orders'">
      <path d="M6 7h12M6 12h12M6 17h8" />
      <rect x="3" y="4" width="18" height="16" rx="2" />
    </g>
    <g v-else-if="name === 'cart'">
      <circle cx="9" cy="20" r="1.5" fill="currentColor" stroke="none" />
      <circle cx="17" cy="20" r="1.5" fill="currentColor" stroke="none" />
      <path d="M3 4h2l2.2 11a2 2 0 0 0 2 1.6h7.9a2 2 0 0 0 2-1.6L20 7H6" />
    </g>
    <g v-else-if="name === 'contact'">
      <path d="M4 5h16v11H8l-4 3Z" />
    </g>
    <g v-else-if="name === 'privacy'">
      <path d="M12 3 5 6v5c0 5 3 8.5 7 10 4-1.5 7-5 7-10V6Z" />
    </g>
    <g v-else-if="name === 'terms'">
      <path d="M7 3h7l5 5v13H7z" />
      <path d="M14 3v5h5M9 13h6M9 17h6" />
    </g>
    <g v-else-if="name === 'credits'">
      <circle cx="12" cy="12" r="9" />
      <path d="M12 8v5l3 2" />
    </g>
    <circle v-else cx="12" cy="12" r="9" />
  </svg>
</template>

<style scoped>
.app-icon {
  display: block;
  flex-shrink: 0;
}
</style>
