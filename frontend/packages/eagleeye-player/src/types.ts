import type { Component } from 'vue'

export type StreamProtocol = 'webrtc' | 'flv' | 'hls' | 'rtmp' | 'rtsp'

export interface StreamURLResponse {
  play_url: string
  protocol?: string
  expires_at?: number
}

export interface SnapshotResponse {
  snapshot_url: string
  timestamp: string
}

export interface PresetInfo {
  preset_no: number
  name: string
}

export interface PTZCommand {
  action: string
  direction?: string
  speed?: number
  duration?: number
  preset_no?: number
  preset_name?: string
}

export interface DataProvider {
  getStreamURL?: (channelId: number, protocol: StreamProtocol) => Promise<StreamURLResponse>
  takeSnapshot?: (channelId: number) => Promise<SnapshotResponse>
  sendPTZCommand?: (channelId: number, command: PTZCommand) => Promise<void>
  startRecord?: (channelId: number) => Promise<void>
  stopRecord?: (channelId: number) => Promise<void>
  getPresets?: (channelId: number) => Promise<PresetInfo[]>
  savePreset?: (channelId: number, preset: { preset_no: number; name: string }) => Promise<void>
}

export interface PlayerProps {
  channelId?: number
  channelName?: string
  streamUrl?: string
  protocol?: StreamProtocol
  ptzEnabled?: boolean
  autoPlay?: boolean
  muted?: boolean
  showControls?: boolean
  showOverlay?: boolean
  dataProvider?: DataProvider
}

export interface PlayerEmits {
  (e: 'snapshot', dataUrl: string): void
  (e: 'record-start'): void
  (e: 'record-stop'): void
  (e: 'error', error: string): void
  (e: 'ptz-command', command: PTZCommand): void
  (e: 'loaded'): void
}

export interface PlayerExposed {
  reconnect: () => void
  handleSnapshot: () => Promise<void>
  toggleRecord: () => void
  toggleFullscreen: () => Promise<void>
  videoElement: HTMLVideoElement | null
}

export interface EagleEyePlayer extends Component {
  new (): {
    $props: PlayerProps
    $emit: PlayerEmits
  }
}
