import { cn } from '@/lib/utils'
import { formatTokens } from '@/lib/format'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import type { UsageState } from '@/lib/types'

interface Props {
  usage: UsageState | null
}

export function ContextBar({ usage }: Props) {
  const pct = usage?.contextPercent ?? 0
  const clamped = Math.min(100, Math.max(0, pct))

  const color =
    pct >= 85
      ? 'bg-destructive'
      : pct >= 60
      ? 'bg-warning'
      : 'bg-success'

  const textColor =
    pct >= 85
      ? 'text-destructive'
      : pct >= 60
      ? 'text-warning'
      : 'text-success'

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <div className="flex min-w-[240px] flex-1 items-center gap-3">
          <span className="whitespace-nowrap text-xs font-medium text-muted-foreground">
            Contexto
          </span>
          <div className="relative h-2 flex-1 overflow-hidden rounded-full bg-secondary">
            <div
              className={cn(
                'absolute left-0 top-0 h-full rounded-full transition-all duration-500 ease-out',
                color
              )}
              style={{ width: `${clamped}%` }}
            />
          </div>
          <span
            className={cn(
              'w-12 text-right font-mono text-xs font-semibold tabular-nums',
              textColor
            )}
          >
            {pct.toFixed(1)}%
          </span>
        </div>
      </TooltipTrigger>
      <TooltipContent>
        {usage && usage.contextWindow > 0 ? (
          <div className="space-y-0.5">
            <div>
              {formatTokens(usage.contextUsed)} /{' '}
              {formatTokens(usage.contextWindow)} tokens
            </div>
            <div className="text-muted-foreground">
              entrada {formatTokens(usage.inputTokens)} · saída{' '}
              {formatTokens(usage.outputTokens)} · cache{' '}
              {formatTokens(usage.cacheTokens)}
            </div>
          </div>
        ) : (
          'Envie uma mensagem para medir o uso da janela de contexto'
        )}
      </TooltipContent>
    </Tooltip>
  )
}
