export interface Message {
  id: string
  role: 'user' | 'assistant' | 'system'
  content: string
  createdAt: string
}

export interface Session {
  id: string
  title: string
  model: string
  messages: Message[]
  createdAt: string
  updatedAt: string
}

export interface Model {
  id: string
  name: string
  description: string
}

export interface AppConfig {
  cc: {
    baseUrl: string
    apiKey: string
    temperature: number
    maxTokens: number
    defaultModel: string
  }
  autoConnect: boolean
}
