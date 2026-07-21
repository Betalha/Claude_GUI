export type Role = 'user' | 'assistant'

export interface ToolCall {
  id: string
  name: string
  input: unknown
  result?: string
}

export interface ChatMessage {
  id: string
  role: Role
  text: string
  tools: ToolCall[]
  streaming?: boolean
  isSkill?: boolean
  skillName?: string
}

export interface UsageState {
  contextUsed: number
  contextWindow: number
  contextPercent: number
  costUSD: number
  model: string
  inputTokens: number
  outputTokens: number
  cacheTokens: number
}

export interface RateLimitState {
  status: string
  resetsAt: number
  rateLimitType: string
  isUsingOverage: boolean
}

export interface SessionInit {
  sessionId: string
  model: string
  skills: string[]
  cwd: string
}

export type BackendState = 'idle' | 'running'
