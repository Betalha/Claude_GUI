import { Sparkles, Plus, Zap } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'

interface Props {
  skills: string[]
  onRunSkill: (name: string) => void
  onNewConversation: () => void
  disabled: boolean
}

export function SkillSidebar({
  skills,
  onRunSkill,
  onNewConversation,
  disabled,
}: Props) {
  return (
    <aside className="flex w-60 shrink-0 flex-col border-r border-border bg-card/40">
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

      <div className="mx-3 my-1 h-px bg-border" />

      <ScrollArea className="flex-1 px-3 py-2">
        {skills.length === 0 ? (
          <p className="px-1 py-4 text-xs leading-relaxed text-muted-foreground">
            As skills aparecem aqui após a primeira mensagem, quando a sessão do
            Claude é iniciada.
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

      <div className="border-t border-border px-4 py-2 text-[10px] text-muted-foreground">
        Clique numa skill para executá-la
      </div>
    </aside>
  )
}
