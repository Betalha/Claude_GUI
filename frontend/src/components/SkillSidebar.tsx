import { Sparkles, Plus, Zap, Folder, X } from 'lucide-react'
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
  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-border bg-card/40">
      <div className="flex items-center justify-between px-4 py-3">
        <div className="flex items-center gap-2">
          <Sparkles className="h-4 w-4 text-primary" />
          <span className="text-sm font-semibold">Skills</span>
        </div>
        <span className="rounded-full bg-secondary px-2 py-0.5 text-[10px] font-medium text-muted-foreground">
          {skills.length}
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

      <div className="mx-3 my-1 h-px shrink-0 bg-border" />

      <ScrollArea className="min-h-0 flex-1 px-3 py-2">
        {skills.length === 0 ? (
          <p className="px-1 py-4 text-xs leading-relaxed text-muted-foreground">
            {skillsDir
              ? 'Nenhuma skill encontrada no diretório selecionado.'
              : 'As skills aparecem aqui após a primeira mensagem, quando a sessão do Claude é iniciada.'}
          </p>
        ) : (
          <div className="flex flex-col gap-1">
            {skills.map((skill) => (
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
