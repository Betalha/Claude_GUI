import { DollarSign, Moon, Sun, Cpu } from 'lucide-react'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Button } from '@/components/ui/button'
import { Badge } from '@/components/ui/badge'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { ContextBar } from './ContextBar'
import { RateLimitBadge } from './RateLimitBadge'
import { formatCost } from '@/lib/format'
import type { UsageState, RateLimitState } from '@/lib/types'

interface Props {
  usage: UsageState | null
  rateLimit: RateLimitState | null
  model: string
  onModelChange: (m: string) => void
  theme: 'dark' | 'light'
  onToggleTheme: () => void
  disabled: boolean
}

const MODELS = [
  { value: 'opus', label: 'Opus' },
  { value: 'sonnet', label: 'Sonnet' },
  { value: 'haiku', label: 'Haiku' },
]

export function TopBar({
  usage,
  rateLimit,
  model,
  onModelChange,
  theme,
  onToggleTheme,
  disabled,
}: Props) {
  return (
    <header className="flex h-14 shrink-0 items-center gap-4 border-b border-border bg-card/60 px-4 backdrop-blur">
      <ContextBar usage={usage} />

      <div className="h-6 w-px bg-border" />

      <div className="flex items-center gap-2">
        <Cpu className="h-3.5 w-3.5 text-muted-foreground" />
        <Select value={model} onValueChange={onModelChange} disabled={disabled}>
          <SelectTrigger className="w-[92px]">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            {MODELS.map((m) => (
              <SelectItem key={m.value} value={m.value}>
                {m.label}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <Tooltip>
        <TooltipTrigger asChild>
          <Badge variant="secondary" className="gap-1 font-mono">
            <DollarSign className="h-3 w-3" />
            {formatCost(usage?.costUSD ?? 0)}
          </Badge>
        </TooltipTrigger>
        <TooltipContent>Custo acumulado da sessão</TooltipContent>
      </Tooltip>

      <RateLimitBadge rateLimit={rateLimit} />

      <div className="ml-auto flex items-center gap-1">
        <Tooltip>
          <TooltipTrigger asChild>
            <Button
              variant="ghost"
              size="icon"
              onClick={onToggleTheme}
              aria-label="Alternar tema"
            >
              {theme === 'dark' ? (
                <Sun className="h-4 w-4" />
              ) : (
                <Moon className="h-4 w-4" />
              )}
            </Button>
          </TooltipTrigger>
          <TooltipContent>
            {theme === 'dark' ? 'Tema claro' : 'Tema escuro'}
          </TooltipContent>
        </Tooltip>
      </div>
    </header>
  )
}
