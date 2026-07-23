import { useEffect, useMemo, useRef, useState } from 'react'
import { Sparkles, Plus, Zap, Folder, X, Search } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'

interface Props {
  skills: string[]
  skillsDir: string
  onRunSkill: (name: string) => void
  onNewConversation: () => void
  onSelectDirectory: () => void
  onClearDirectory: () => void
  disabled: boolean
}

export function SkillSidebar({
  skills,
  skillsDir,
  onRunSkill,
  onNewConversation,
  onSelectDirectory,
  onClearDirectory,
  disabled,
}: Props) {
  const [query, setQuery] = useState('')
  const searchRef = useRef<HTMLInputElement>(null)

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    if (!q) return skills
    return skills.filter((s) => s.toLowerCase().includes(q))
  }, [skills, query])

  // Ctrl/Cmd+F foca a busca de skills (a webview não tem "localizar" nativo).
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f') {
        if (skills.length === 0) return
        e.preventDefault()
        searchRef.current?.focus()
        searchRef.current?.select()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [skills.length])

  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-border bg-card/40">
      <div className="flex items-center justify-between px-4 py-3">
        <div className="flex items-center gap-2">
          <Sparkles className="h-4 w-4 text-primary" />
          <span className="text-sm font-semibold">Skills</span>
        </div>
        <span className="rounded-full bg-secondary px-2 py-0.5 text-[10px] font-medium text-muted-foreground">
          {query.trim() ? `${filtered.length}/${skills.length}` : skills.length}
        </span>
      </div>

      <div className="px-3 pb-2">
        <Button
          variant="secondary"
          size="sm"
          className="w-full justify-start"
          onClick={onNewConversation}
        >
          <Plus className="h-4 w-4" />
          Nova conversa
        </Button>
      </div>

      {skills.length > 0 && (
        <div className="px-3 pb-1">
          <div className="flex items-center gap-2 rounded-md border border-border bg-background px-2 py-1.5 focus-within:border-ring focus-within:ring-1 focus-within:ring-ring">
            <Search className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            <input
              ref={searchRef}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onKeyDown={(e) => e.key === 'Escape' && setQuery('')}
              placeholder="Buscar skill…"
              className="min-w-0 flex-1 bg-transparent text-xs outline-none placeholder:text-muted-foreground"
            />
            {query && (
              <button
                type="button"
                onClick={() => setQuery('')}
                aria-label="Limpar busca"
                className="shrink-0 rounded p-0.5 text-muted-foreground hover:bg-accent hover:text-foreground"
              >
                <X className="h-3 w-3" />
              </button>
            )}
          </div>
        </div>
      )}

      <div className="mx-3 my-1 h-px shrink-0 bg-border" />

      <ScrollArea className="min-h-0 flex-1 px-3 py-2">
        {skills.length === 0 ? (
          <p className="px-1 py-4 text-xs leading-relaxed text-muted-foreground">
            {skillsDir
              ? 'Nenhuma skill encontrada no diretório selecionado.'
              : 'As skills aparecem aqui após a primeira mensagem, quando a sessão do Claude é iniciada.'}
          </p>
        ) : filtered.length === 0 ? (
          <p className="px-1 py-4 text-xs leading-relaxed text-muted-foreground">
            Nenhuma skill corresponde a “{query.trim()}”.
          </p>
        ) : (
          <div className="flex flex-col gap-1">
            {filtered.map((skill) => (
              <Tooltip key={skill}>
                <TooltipTrigger asChild>
                  <Button
                    variant="ghost"
                    size="sm"
                    disabled={disabled}
                    onClick={() => onRunSkill(skill)}
                    className="group w-full justify-start text-left font-normal"
                  >
                    <Zap className="h-3.5 w-3.5 text-muted-foreground group-hover:text-primary" />
                    <span className="truncate">{skill}</span>
                  </Button>
                </TooltipTrigger>
                <TooltipContent side="right">
                  Executar <span className="font-mono">/{skill}</span>
                </TooltipContent>
              </Tooltip>
            ))}
          </div>
        )}
      </ScrollArea>

      <div className="shrink-0 border-t border-border px-3 py-2">
        {skillsDir ? (
          <div className="flex items-center gap-1">
            <Tooltip>
              <TooltipTrigger asChild>
                <span className="flex-1 truncate rounded bg-secondary/50 px-2 py-1 text-[11px] text-muted-foreground">
                  {skillsDir}
                </span>
              </TooltipTrigger>
              <TooltipContent side="right">
                {skillsDir}
              </TooltipContent>
            </Tooltip>
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  variant="ghost"
                  size="icon"
                  className="h-6 w-6 shrink-0"
                  onClick={onClearDirectory}
                >
                  <X className="h-3 w-3" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="right">
                Usar skills do CLI
              </TooltipContent>
            </Tooltip>
          </div>
        ) : (
          <Button
            variant="outline"
            size="sm"
            className="w-full justify-start"
            onClick={onSelectDirectory}
          >
            <Folder className="h-3.5 w-3.5" />
            Selecionar pasta...
          </Button>
        )}
      </div>
    </aside>
  )
}
