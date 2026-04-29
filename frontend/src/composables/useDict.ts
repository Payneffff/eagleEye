import { ref } from 'vue'
import { getDictsByType, getDicts, type DictItem } from '@/api/system'

const dictCache = ref<Record<string, DictItem[]>>({})
const loading = ref(false)

export function useDict() {
  const fetchDictByType = async (type: string) => {
    if (dictCache.value[type]) return dictCache.value[type]
    try {
      const res = await getDictsByType(type) as any as DictItem[]
      dictCache.value[type] = res || []
      return dictCache.value[type]
    } catch {
      return []
    }
  }

  const fetchAllDicts = async () => {
    if (Object.keys(dictCache.value).length > 0) return dictCache.value
    loading.value = true
    try {
      const res = await getDicts() as any as Record<string, DictItem[]>
      dictCache.value = res || {}
      return dictCache.value
    } catch {
      return {}
    } finally {
      loading.value = false
    }
  }

  const getDictLabel = (type: string, code: string | number) => {
    const items = dictCache.value[type] || []
    const item = items.find(d => String(d.dict_code) === String(code))
    return item?.dict_value || String(code)
  }

  const getDictItems = (type: string) => {
    return dictCache.value[type] || []
  }

  return {
    dictCache,
    loading,
    fetchDictByType,
    fetchAllDicts,
    getDictLabel,
    getDictItems,
  }
}
