import { ref } from 'vue'

export function useConfirm() {
  const visible = ref(false)
  const title = ref('')
  const message = ref('')
  const resolveRef = ref<((value: boolean) => void) | null>(null)

  function show(options: { title?: string; message: string }): Promise<boolean> {
    title.value = options.title || '确认操作'
    message.value = options.message
    visible.value = true

    return new Promise((resolve) => {
      resolveRef.value = resolve
    })
  }

  function confirm() {
    visible.value = false
    if (resolveRef.value) { resolveRef.value(true); resolveRef.value = null }
  }

  function cancel() {
    visible.value = false
    if (resolveRef.value) { resolveRef.value(false); resolveRef.value = null }
  }

  return { visible, title, message, show, confirm, cancel }
}
