<template>
  <button
    class="flex h-10 w-10 items-center justify-center rounded-md bg-gray-50 text-gray-600 hover:bg-[#667eea] hover:text-white active:scale-95 dark:bg-gray-700 dark:text-gray-300"
    @mousedown="$emit('press', dir)"
    @mouseup="$emit('release')"
    @mouseleave="$emit('release')"
    @touchstart.prevent="$emit('press', dir)"
    @touchend.prevent="$emit('release')"
  >{{ arrow }}</button>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ dir: string }>()
defineEmits<{ (e: 'press', dir: string): void; (e: 'release'): void }>()

const arrows: Record<string, string> = {
  up: '↑', down: '↓', left: '←', right: '→',
  left_up: '↖', right_up: '↗', left_down: '↙', right_down: '↘',
}
const arrow = computed(() => arrows[props.dir] || '●')
</script>
