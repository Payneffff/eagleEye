import { ref, computed } from 'vue'

export function usePagination(defaultPageSize = 20) {
  const page = ref(1)
  const pageSize = ref(defaultPageSize)
  const total = ref(0)

  const totalPages = computed(() => Math.ceil(total.value / pageSize.value) || 1)
  const hasPrev = computed(() => page.value > 1)
  const hasNext = computed(() => page.value < totalPages.value)

  function reset() { page.value = 1 }
  function prev() { if (hasPrev.value) page.value-- }
  function next() { if (hasNext.value) page.value++ }

  return { page, pageSize, total, totalPages, hasPrev, hasNext, reset, prev, next }
}
