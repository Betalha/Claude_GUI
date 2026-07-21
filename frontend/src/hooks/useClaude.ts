import { useCallback, useEffect, useRef, useState } from 'react'
import { EventsOn, EventsOff } from '../../wailsjs/runtime/runtime'
import {
  SendMessage,
  RunSkill,
  SetModel,
  NewConversation,
  CheckClaudeCLI,
  SelectSkillsDirectory,
  ListSkillsFromDirectory,
  GetSkillsDir,
  ClearSkillsDir,
  GetSkillContent,
} from '../../wailsjs/go/main/App'
import type {
  ChatMessage,
  UsageState,
  RateLimitState,
  SessionInit,
  BackendState,
  ToolCall,
} from '@/lib/types'

let idCounter = 0
const nextId = () => `m${Date.now()}_${idCounter++}`

interface CliStatus {
  available: boolean
  version?: string
  path?: string
  error?: string
}

export function useClaude() {
  const [messages, setMessages] = useState<ChatMessage[]>([])
  const [skills, setSkills] = useState<string[]>([])
  const [skillsFromCLI, setSkillsFromCLI] = useState<string[]>([])
  const [usage, setUsage] = useState<UsageState | null>(null)
  const [rateLimit, setRateLimit] = useState<RateLimitState | null>(null)
  const [state, setState] = useState<BackendState>('idle')
  const [session, setSession] = useState<SessionInit | null>(null)
  const [model, setModelState] = useState<string>('opus')
  const [cliStatus, setCliStatus] = useState<CliStatus | null>(null)
  const [skillsDir, setSkillsDir] = useState<string>('')

  // id da mensagem assistant em construção
  const activeAssistant = useRef<string | null>(null)

  const skillsDirRef = useRef(skillsDir)
  skillsDirRef.current = skillsDir

  const ensureAssistant = useCallback((): string => {
    if (activeAssistant.current) return activeAssistant.current
    const id = nextId()
    activeAssistant.current = id
    setMessages((prev) => [
      ...prev,
      { id, role: 'assistant', text: '', tools: [], streaming: true },
    ])
    return id
  }, [])

  useEffect(() => {
    CheckClaudeCLI().then((s) => setCliStatus(s as CliStatus))
    GetSkillsDir().then((d) => {
      if (d) {
        setSkillsDir(d)
        ListSkillsFromDirectory(d).then((s) => {
          if (s?.length) setSkills(s)
        })
      }
    })

    EventsOn('claude:session_init', (p: SessionInit) => {
      setSession(p)
      setSkillsFromCLI(p.skills ?? [])
      if (!skillsDirRef.current && p.skills?.length) setSkills(p.skills)
    })

    EventsOn('claude:chunk', (p: { text: string }) => {
      const id = ensureAssistant()
      setMessages((prev) =>
        prev.map((m) => (m.id === id ? { ...m, text: m.text + p.text } : m))
      )
    })

    EventsOn(
      'claude:tool_use',
      (p: { id: string; name: string; input: unknown }) => {
        const id = ensureAssistant()
        const tool: ToolCall = { id: p.id, name: p.name, input: p.input }
        setMessages((prev) =>
          prev.map((m) =>
            m.id === id ? { ...m, tools: [...m.tools, tool] } : m
          )
        )
      }
    )

    EventsOn(
      'claude:tool_result',
      (p: { toolUseId: string; content: unknown }) => {
        const resultText =
          typeof p.content === 'string'
            ? p.content
            : JSON.stringify(p.content)
        setMessages((prev) =>
          prev.map((m) => ({
            ...m,
            tools: m.tools.map((t) =>
              t.id === p.toolUseId ? { ...t, result: resultText } : t
            ),
          }))
        )
      }
    )

    EventsOn('claude:usage', (p: UsageState) => setUsage(p))
    EventsOn('claude:rate_limit', (p: RateLimitState) => setRateLimit(p))

    EventsOn('claude:status', (p: { state: BackendState }) => {
      setState(p.state)
      if (p.state === 'idle') {
        // finaliza a mensagem em streaming
        const id = activeAssistant.current
        if (id) {
          setMessages((prev) =>
            prev.map((m) => (m.id === id ? { ...m, streaming: false } : m))
          )
        }
        activeAssistant.current = null
      }
    })

    EventsOn('claude:error', (p: { message: string }) => {
      const id = activeAssistant.current
      if (id) {
        setMessages((prev) =>
          prev.map((m) =>
            m.id === id
              ? {
                  ...m,
                  streaming: false,
                  text:
                    m.text +
                    (m.text ? '\n\n' : '') +
                    '> ⚠️ **Erro:** ' +
                    p.message,
                }
              : m
          )
        )
      } else {
        setMessages((prev) => [
          ...prev,
          {
            id: nextId(),
            role: 'assistant',
            text: '> ⚠️ **Erro:** ' + p.message,
            tools: [],
          },
        ])
      }
      activeAssistant.current = null
      setState('idle')
    })

    return () => {
      EventsOff('claude:session_init')
      EventsOff('claude:chunk')
      EventsOff('claude:tool_use')
      EventsOff('claude:tool_result')
      EventsOff('claude:usage')
      EventsOff('claude:rate_limit')
      EventsOff('claude:status')
      EventsOff('claude:error')
    }
  }, [ensureAssistant])

  const send = useCallback(
    (text: string) => {
      const trimmed = text.trim()
      if (!trimmed || state === 'running') return
      setMessages((prev) => [
        ...prev,
        { id: nextId(), role: 'user', text: trimmed, tools: [] },
      ])
      SendMessage(trimmed)
    },
    [state]
  )

  const runSkill = useCallback(
    async (name: string) => {
      if (state === 'running') return
      if (skillsDir) {
        const content = await GetSkillContent(name)
        if (!content) return
        setMessages((prev) => [
          ...prev,
          {
            id: nextId(),
            role: 'user',
            text: content,
            tools: [],
            isSkill: true,
            skillName: name,
          },
        ])
        SendMessage(content)
      } else {
        setMessages((prev) => [
          ...prev,
          {
            id: nextId(),
            role: 'user',
            text: '/' + name,
            tools: [],
            isSkill: true,
            skillName: name,
          },
        ])
        RunSkill(name)
      }
    },
    [state, skillsDir]
  )

  const changeModel = useCallback((m: string) => {
    setModelState(m)
    SetModel(m)
  }, [])

  const newConversation = useCallback(() => {
    NewConversation()
    setMessages([])
    setUsage(null)
    setSession(null)
    activeAssistant.current = null
    setState('idle')
  }, [])

  const selectSkillsDir = useCallback(async () => {
    const dir = await SelectSkillsDirectory()
    if (!dir) return
    setSkillsDir(dir)
    const list = await ListSkillsFromDirectory(dir)
    if (list?.length) {
      setSkills(list)
    } else {
      setSkills([])
    }
  }, [])

  const clearSkillsDir = useCallback(() => {
    ClearSkillsDir()
    setSkillsDir('')
    if (skillsFromCLI.length) {
      setSkills(skillsFromCLI)
    } else {
      setSkills([])
    }
  }, [skillsFromCLI])

  return {
    messages,
    skills,
    skillsDir,
    usage,
    rateLimit,
    state,
    session,
    model,
    cliStatus,
    send,
    runSkill,
    changeModel,
    newConversation,
    selectSkillsDir,
    clearSkillsDir,
  }
}
