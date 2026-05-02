import { ref, type Ref } from 'vue'
import type { DataProvider, StreamProtocol, PTZCommand } from './types'

export function usePlayer(channelId?: Ref<number | undefined>, provider?: DataProvider) {
  const loading = ref(false)
  const error = ref('')
  const isPlaying = ref(false)
  const isRecording = ref(false)
  const isFullscreen = ref(false)
  const currentProtocol = ref<StreamProtocol>('flv')

  function handleError(err: string) { error.value = err; loading.value = false }
  function handleLoaded() { loading.value = false; isPlaying.value = true }
  function clearError() { error.value = '' }

  return {
    loading, error, isPlaying, isRecording, isFullscreen, currentProtocol,
    handleError, handleLoaded, clearError,
  }
}

export type { StreamProtocol, PTZCommand, DataProvider }
