import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Message, Session, Model, AppConfig } from '../types/chat'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'

// Wails bindings
const AppBindings = (window as any).go?.main?.App || {}

interface InitialState {
  connected: boolean
  models: Model[]
  sessions: Session[]
  currentSession: Session | null
  currentModel: string
  config: AppConfig
}

export const useChatStore = defineStore('chat', () => {
  const connected = ref(false)
  const connecting = ref(true)
  const sessions = ref<Session[]>([])
  const currentSession = ref<Session | null>(null)
  const models = ref<Model[]>([])
  const currentModel = ref('')
  const isGenerating = ref(false)
  const streamingMessageId = ref('')
  const streamingContent = ref('')
  let eventListenersSetup = false

  // 初始化事件监听（只注册一次）
  function setupEventListeners() {
    if (eventListenersSetup) return
    eventListenersSetup = true

    EventsOn('connection:success', () => {
      connected.value = true
      connecting.value = false
    })

    EventsOn('connection:failed', (_err: string) => {
      connected.value = false
      connecting.value = false
    })

    EventsOn('models:updated', (modelList: Model[]) => {
      models.value = modelList
    })

    EventsOn('sessions:loaded', (sessionList: Session[]) => {
      sessions.value = sessionList
    })

    EventsOn('session:created', (session: Session) => {
      sessions.value.unshift(session)
    })

    EventsOn('session:switched', (session: Session) => {
      currentSession.value = session
      currentModel.value = session.model
    })

    EventsOn('session:deleted', (sessionId: string) => {
      sessions.value = sessions.value.filter(s => s.id !== sessionId)
    })

    EventsOn('session:renamed', (data: { id: string; title: string }) => {
      const idx = sessions.value.findIndex(s => s.id === data.id)
      if (idx !== -1) {
        sessions.value[idx].title = data.title
      }
      if (currentSession.value && currentSession.value.id === data.id) {
        currentSession.value.title = data.title
      }
    })

    EventsOn('model:changed', (modelId: string) => {
      currentModel.value = modelId
    })

    EventsOn('chat:user_message', (msg: Message) => {
      if (currentSession.value) {
        currentSession.value.messages.push(msg)
      }
    })

    EventsOn('chat:assistant_start', (msg: Message) => {
      isGenerating.value = true
      streamingMessageId.value = msg.id
      streamingContent.value = ''
      if (currentSession.value) {
        currentSession.value.messages.push(msg)
      }
    })

    EventsOn('chat:assistant_chunk', (data: { messageId: string; content: string }) => {
      streamingContent.value += data.content
      if (currentSession.value) {
        const msg = currentSession.value.messages.find(m => m.id === data.messageId)
        if (msg) {
          msg.content = streamingContent.value
        }
      }
    })

    EventsOn('chat:assistant_done', (_data: { messageId: string; content: string }) => {
      isGenerating.value = false
      streamingMessageId.value = ''
      streamingContent.value = ''
    })

    EventsOn('chat:error', (_err: string) => {
      isGenerating.value = false
      streamingMessageId.value = ''
      streamingContent.value = ''
    })
  }

  function cleanupEventListeners() {
    if (!eventListenersSetup) return
    eventListenersSetup = false

    EventsOff('connection:success')
    EventsOff('connection:failed')
    EventsOff('models:updated')
    EventsOff('sessions:loaded')
    EventsOff('session:created')
    EventsOff('session:switched')
    EventsOff('session:deleted')
    EventsOff('session:renamed')
    EventsOff('model:changed')
    EventsOff('chat:user_message')
    EventsOff('chat:assistant_start')
    EventsOff('chat:assistant_chunk')
    EventsOff('chat:assistant_done')
    EventsOff('chat:error')
  }

  // 主动加载初始状态（关键：前端挂载后主动调用，避免事件时序问题）
  async function loadInitialState(): Promise<InitialState | null> {
    try {
      if (AppBindings.GetInitialState) {
        const state: InitialState = await AppBindings.GetInitialState()
        connected.value = state.connected
        connecting.value = false
        models.value = state.models || []
        sessions.value = state.sessions || []
        currentSession.value = state.currentSession
        currentModel.value = state.currentModel
        return state
      }
    } catch (e) {
      console.error('Failed to load initial state:', e)
      connecting.value = false
    }
    return null
  }

  async function sendMessage(msg?: string) {
    const message = msg || ''
    if (!message || isGenerating.value) return
    
    if (AppBindings.SendMessage) {
      await AppBindings.SendMessage({ message })
    }
  }

  function stopGenerating() {
    if (AppBindings.StopGeneration) {
      AppBindings.StopGeneration()
    }
    isGenerating.value = false
    streamingMessageId.value = ''
  }

  async function createNewSession() {
    if (AppBindings.CreateSession) {
      await AppBindings.CreateSession()
    }
  }

  async function switchToSession(sessionId: string) {
    if (AppBindings.SwitchSession) {
      await AppBindings.SwitchSession(sessionId)
    }
  }

  async function removeSession(sessionId: string) {
    if (AppBindings.DeleteSession) {
      await AppBindings.DeleteSession(sessionId)
    }
  }

  async function changeModel(modelId: string) {
    if (AppBindings.SetCurrentModel) {
      await AppBindings.SetCurrentModel(modelId)
    }
  }

  async function getConfig(): Promise<AppConfig | null> {
    if (AppBindings.GetConfig) {
      return await AppBindings.GetConfig()
    }
    return null
  }

  async function saveConfig(cfg: AppConfig) {
    if (AppBindings.SaveConfig) {
      return await AppBindings.SaveConfig(cfg)
    }
  }

  return {
    connected,
    connecting,
    sessions,
    currentSession,
    models,
    currentModel,
    isGenerating,
    streamingMessageId,
    streamingContent,
    setupEventListeners,
    cleanupEventListeners,
    loadInitialState,
    sendMessage,
    stopGenerating,
    createNewSession,
    switchToSession,
    removeSession,
    changeModel,
    getConfig,
    saveConfig,
  }
})
