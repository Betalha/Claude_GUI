/**
 * Ponte entre o frontend e o backend.
 *
 * O mesmo bundle React roda em dois transportes:
 *  - **desktop**: dentro da webview do Wails, usando os bindings gerados;
 *  - **navegador**: contra o modo servidor, via `fetch` + SSE.
 *
 * A escolha é feita em runtime, então não há build separado do frontend.
 */
import * as wails from '../../wailsjs/go/main/App'
import { EventsOn as wailsOn, EventsOff as wailsOff } from '../../wailsjs/runtime/runtime'

export interface DirListing {
  path: string
  parent: string
  dirs: string[]
}

/** O Wails injeta window.go antes de carregar o bundle. Checado sob demanda
 *  para não depender da ordem de avaliação dos módulos. */
function isWails(): boolean {
  return typeof (window as any).go?.main?.App !== 'undefined'
}

/** Token opcional do modo servidor (NUEVO_TOKEN), via ?token=... na URL. */
const token = new URLSearchParams(window.location.search).get('token') ?? ''

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (token) headers['X-Auth-Token'] = token

  const res = await fetch(path, { ...init, headers: { ...headers, ...init?.headers } })
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error((body as any).error || `${res.status} ${res.statusText}`)
  }
  return res.json() as Promise<T>
}

const post = <T,>(path: string, body?: unknown) =>
  api<T>(path, { method: 'POST', body: body === undefined ? undefined : JSON.stringify(body) })

// ---- eventos ----

let source: EventSource | null = null
const listeners = new Map<string, Set<(data: any) => void>>()

function ensureSource(): EventSource {
  if (!source) {
    source = new EventSource(token ? `/api/events?token=${encodeURIComponent(token)}` : '/api/events')
  }
  return source
}

export function EventsOn(event: string, cb: (data: any) => void): void {
  if (isWails()) {
    wailsOn(event, cb)
    return
  }
  const es = ensureSource()
  let set = listeners.get(event)
  if (!set) {
    set = new Set()
    listeners.set(event, set)
    // um único listener nativo por nome; o fan-out é nosso, para que
    // EventsOff(event) consiga remover todos os callbacks daquele nome.
    es.addEventListener(event, (e: MessageEvent) => {
      let payload: unknown
      try {
        payload = JSON.parse(e.data)
      } catch {
        payload = e.data
      }
      listeners.get(event)?.forEach((fn) => fn(payload))
    })
  }
  set.add(cb)
}

export function EventsOff(event: string): void {
  if (isWails()) {
    wailsOff(event)
    return
  }
  listeners.get(event)?.clear()
}

// ---- bindings ----

export function CheckClaudeCLI(): Promise<Record<string, any>> {
  return isWails() ? wails.CheckClaudeCLI() : api('/api/cli')
}

/** Estado do backend na hora em que a UI carrega — um F5 no meio de um turno
 *  zera o estado do frontend, mas o turno continua rodando lá atrás. */
export function GetStatus(): Promise<{ busy: boolean }> {
  return isWails()
    ? wails.IsBusy().then((busy) => ({ busy }))
    : api<{ busy: boolean }>('/api/status')
}

export function SendMessage(text: string): Promise<any> {
  return isWails() ? wails.SendMessage(text) : post('/api/message', { text })
}

export function RunSkill(name: string): Promise<any> {
  return isWails() ? wails.RunSkill(name) : post('/api/skill', { name })
}

export function SetModel(model: string): Promise<any> {
  return isWails() ? wails.SetModel(model) : post('/api/model', { model })
}

export function NewConversation(): Promise<any> {
  return isWails() ? wails.NewConversation() : post('/api/new')
}

export function GetSkillsDir(): Promise<string> {
  return isWails()
    ? wails.GetSkillsDir()
    : api<{ dir: string }>('/api/skills-dir').then((r) => r.dir)
}

export function ClearSkillsDir(): Promise<any> {
  return isWails()
    ? wails.ClearSkillsDir()
    : api('/api/skills-dir', { method: 'DELETE' })
}

export function ListSkillsFromDirectory(dir: string): Promise<string[]> {
  return isWails()
    ? wails.ListSkillsFromDirectory(dir)
    : api<string[]>(`/api/skills?dir=${encodeURIComponent(dir)}`)
}

/** Adota um diretório como fonte de skills e devolve as skills encontradas. */
export function UseSkillsDirectory(dir: string): Promise<string[]> {
  return isWails()
    ? wails.UseSkillsDirectory(dir)
    : post<{ dir: string; skills: string[] }>('/api/skills-dir', { dir }).then(
        (r) => r.skills ?? []
      )
}

/** Lista os subdiretórios de um caminho — base do seletor de pastas. */
export function BrowseDirectory(path: string): Promise<DirListing> {
  return isWails()
    ? wails.BrowseDirectory(path)
    : api<DirListing>(`/api/browse?path=${encodeURIComponent(path)}`)
}
