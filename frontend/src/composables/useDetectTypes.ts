import { ref, computed } from 'vue'
import { getDetectTypes as getDetectTypesApi, createDetectType as createDetectTypeApi, updateDetectType as updateDetectTypeApi, deleteDetectType as deleteDetectTypeApi } from '@/api/channel'
import { BUILTIN_DETECT_TYPES } from '@/lib/constants'

export interface DetectType {
  id: number
  code: string
  name: string
  category: string
  icon: string
  description: string
  color: string
  is_builtin: number
  sort_order: number
  status: number
}

const detectTypes = ref<DetectType[]>([])
const loaded = ref(false)

const COLOR_PALETTE = [
  'text-blue-700', 'text-red-700', 'text-orange-700', 'text-green-700',
  'text-purple-700', 'text-cyan-700', 'text-amber-700', 'text-rose-700',
  'text-indigo-700', 'text-pink-700', 'text-teal-700', 'text-violet-700',
]

const BG_COLOR_PALETTE = [
  'bg-blue-100', 'bg-red-100', 'bg-orange-100', 'bg-green-100',
  'bg-purple-100', 'bg-cyan-100', 'bg-amber-100', 'bg-rose-100',
  'bg-indigo-100', 'bg-pink-100', 'bg-teal-100', 'bg-violet-100',
]

export function useDetectTypes() {
  const typeMap = computed(() => {
    const map: Record<string, { label: string; color: string; bgColor: string; category: string; description: string }> = {}
    for (const [code, info] of Object.entries(BUILTIN_DETECT_TYPES)) {
      map[code] = info
    }
    for (let i = 0; i < detectTypes.value.length; i++) {
      const t = detectTypes.value[i]
      const builtin = BUILTIN_DETECT_TYPES[t.code]
      map[t.code] = builtin
        ? { ...builtin, label: t.name, description: t.description }
        : { label: t.name, color: COLOR_PALETTE[i % COLOR_PALETTE.length], bgColor: BG_COLOR_PALETTE[i % BG_COLOR_PALETTE.length], category: t.category, description: t.description }
    }
    return map
  })

  async function fetchDetectTypes() {
    if (loaded.value) return detectTypes.value
    try {
      const data = await getDetectTypesApi() as any
      detectTypes.value = data?.list || data || []
      loaded.value = true
    } catch {
      detectTypes.value = Object.entries(BUILTIN_DETECT_TYPES).map(([code, info], idx) => ({
        id: idx + 1, code, name: info.label, category: info.category,
        icon: '', description: info.description, color: '',
        is_builtin: 1, sort_order: idx + 1, status: 1,
      }))
      loaded.value = true
    }
    return detectTypes.value
  }

  async function createDetectType(data: Partial<DetectType>) {
    const res = await createDetectTypeApi(data) as any
    loaded.value = false
    await fetchDetectTypes()
    return res
  }

  async function updateDetectType(id: number, data: Partial<DetectType>) {
    const res = await updateDetectTypeApi(id, data) as any
    loaded.value = false
    await fetchDetectTypes()
    return res
  }

  async function deleteDetectType(id: number) {
    await deleteDetectTypeApi(id)
    loaded.value = false
    await fetchDetectTypes()
  }

  function getTypeName(code: string): string {
    return typeMap.value[code]?.label || code
  }

  function getTypeColor(code: string): string {
    return typeMap.value[code]?.color || 'text-gray-700'
  }

  function getTypeBgColor(code: string): string {
    return typeMap.value[code]?.bgColor || 'bg-gray-100'
  }

  return {
    detectTypes,
    typeMap,
    fetchDetectTypes,
    createDetectType,
    updateDetectType,
    deleteDetectType,
    getTypeName,
    getTypeColor,
    getTypeBgColor,
  }
}
