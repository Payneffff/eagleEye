<template>
  <button
    :class="[
      'inline-flex h-7 w-7 items-center justify-center rounded transition-all active:scale-90',
      active
        ? 'bg-[#667eea]/40 text-white'
        : 'bg-white/10 text-white hover:bg-white/20'
    ]"
  >
    <slot />
  </button>
</template>

<script setup lang="ts">
defineProps<{ active?: boolean }>()
</script>
