/**
 * Ponte entre o frontend e o backend Go.
 *
 * O app roda dentro da webview do Wails: o backend expõe os métodos de `App`
 * como bindings gerados (em `wailsjs/`), e emite eventos via runtime do Wails.
 * Este módulo é só um encapsulamento fino sobre esses bindings, para o resto do
 * frontend não importar de `wailsjs/` diretamente.
 */
import * as wails from '../../wailsjs/go/main/App'
import { EventsOn as wailsOn, EventsOff as wailsOff } from '../../wailsjs/runtime/runtime'

export interface DirListing {
  path: string
  parent: string
  dirs: string[]
  files: string[]
}

// ---- eventos ----

export function EventsOn(event: string, cb: (data: any) => void): void {
  wailsOn(event, cb)
}

export function EventsOff(event: string): void {
  wailsOff(event)
}

// ---- bindings ----

export function CheckClaudeCLI(): Promise<Record<string, any>> {
  return wails.CheckClaudeCLI()
}

/** Estado do backend na hora em que a UI carrega — se um turno estava em
 *  andamento, o próximo envio não deve ser recusado sem explicação. */
export function GetStatus(): Promise<{ busy: boolean }> {
  return wails.IsBusy().then((busy) => ({ busy }))
}

export function SendMessage(text: string): Promise<any> {
  return wails.SendMessage(text)
}

export function RunSkill(name: string): Promise<any> {
  return wails.RunSkill(name)
}

export function SetModel(model: string): Promise<any> {
  return wails.SetModel(model)
}

export function NewConversation(): Promise<any> {
  return wails.NewConversation()
}

export function GetSkillsDir(): Promise<string> {
  return wails.GetSkillsDir()
}

export function ClearSkillsDir(): Promise<any> {
  return wails.ClearSkillsDir()
}

export function ListSkillsFromDirectory(dir: string): Promise<string[]> {
  return wails.ListSkillsFromDirectory(dir)
}

/** Adota um diretório como fonte de skills e devolve as skills encontradas. */
export function UseSkillsDirectory(dir: string): Promise<string[]> {
  return wails.UseSkillsDirectory(dir)
}

/** Lista os subdiretórios de um caminho — base do seletor de pastas. */
export function BrowseDirectory(path: string): Promise<DirListing> {
  return wails.BrowseDirectory(path)
}
