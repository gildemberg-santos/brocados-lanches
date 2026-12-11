<script setup lang="ts">
defineProps<{ name: string }>()
</script>

<template>
  <svg
    class="admin-nav-icon"
    width="20"
    height="20"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="2"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <g v-if="name === 'admin-dashboard'">
      <rect x="3" y="3" width="8" height="8" rx="2" />
      <rect x="13" y="3" width="8" height="8" rx="2" />
      <rect x="3" y="13" width="8" height="8" rx="2" />
      <rect x="13" y="13" width="8" height="8" rx="2" />
    </g>
    <g v-else-if="name === 'admin-orders'">
      <path d="M6 3h12v18l-2-1-2 1-2-1-2 1-2-1-2 1Z" />
      <path d="M9 8h6M9 12h6M9 16h4" />
    </g>
    <g v-else-if="name === 'admin-cashier'">
      <path d="M4 7h16v10a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2Z" />
      <path d="M8 7V5a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2" />
      <circle cx="12" cy="13" r="2" />
    </g>
    <g v-else-if="name === 'admin-products'">
      <path d="M12 3 4 7.5v9L12 21l8-4.5v-9Z" />
      <path d="M12 3v18M4 7.5l8 4.5 8-4.5" />
    </g>
    <g v-else-if="name === 'admin-categories'">
      <path
        d="M20 13 13 20a2 2 0 0 1-2.83 0L4 13.83A2 2 0 0 1 3.41 12.41L3 5l7.41.41a2 2 0 0 1 1.42.59L20 14.17A2 2 0 0 1 20 13Z"
      />
      <circle cx="7.5" cy="7.5" r="1" fill="currentColor" stroke="none" />
    </g>
    <g v-else-if="name === 'admin-addons'">
      <circle cx="12" cy="12" r="9" />
      <path d="M12 8v8M8 12h8" />
    </g>
    <g v-else-if="name === 'admin-zones'">
      <path d="M12 21s7-6 7-11a7 7 0 1 0-14 0c0 5 7 11 7 11Z" />
      <circle cx="12" cy="10" r="2.5" />
    </g>
    <g v-else-if="name === 'admin-store'">
      <path d="M3 9l1.5-4.5h15L21 9" />
      <path d="M3 9a2.5 2.5 0 0 0 5 0 2.5 2.5 0 0 0 5 0 2.5 2.5 0 0 0 5 0 2.5 2.5 0 0 0 3 0" />
      <path d="M5 11.5V21h14v-9.5M9 21v-5h6v5" />
    </g>
    <g v-else-if="name === 'admin-webhook'">
      <path d="M10 13a5 5 0 0 1 0-7l1-1a5 5 0 0 1 7 7l-1 1" />
      <path d="M14 11a5 5 0 0 1 0 7l-1 1a5 5 0 0 1-7-7l1-1" />
    </g>
    <g v-else-if="name === 'admin-pix'">
      <path d="M12 3 4.5 10.5 12 18l7.5-7.5Z" />
      <path d="M8.5 14.5 12 18l3.5-3.5" />
    </g>
    <g v-else-if="name === 'admin-print'">
      <path d="M7 9V3h10v6" />
      <path d="M7 17H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-2" />
      <path d="M7 14h10v7H7Z" />
    </g>
    <g v-else-if="name === 'admin-account'">
      <circle cx="12" cy="8" r="4" />
      <path d="M4 21c0-4.4 3.6-7 8-7s8 2.6 8 7" />
    </g>
    <g v-else-if="name === 'admin-users'">
      <circle cx="9" cy="8" r="3.5" />
      <path d="M2 21c0-3.9 3.1-6.5 7-6.5s7 2.6 7 6.5" />
      <path d="M16 11a3 3 0 1 0 0-6M17 14.5c2.5 0 5 1.7 5 4.5" />
    </g>
    <g v-else-if="name === 'admin-audit'">
      <path d="M12 3 5 6v5c0 5 3 8.5 7 10 4-1.5 7-5 7-10V6Z" />
      <path d="M9 12l2 2 4-4" />
    </g>
    <circle v-else cx="12" cy="12" r="9" />
  </svg>
</template>

<style scoped>
.admin-nav-icon {
  display: block;
  flex-shrink: 0;
}
</style>
