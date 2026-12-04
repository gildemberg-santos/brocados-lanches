<script setup lang="ts">
defineProps<{
  count: number
}>()
</script>

<template>
  <span v-if="count > 0" class="count-badge" aria-hidden="true">
    {{ count }}
  </span>
</template>

<style scoped>
.count-badge {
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
</style>
