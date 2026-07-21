import { useEffect, useState } from 'react'
import { Clock, ShieldCheck, ShieldAlert } from 'lucide-react'
import { Badge } from '@/components/ui/badge'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { formatCountdown } from '@/lib/format'
import type { RateLimitState } from '@/lib/types'

interface Props {
  rateLimit: RateLimitState | null
}

export function RateLimitBadge({ rateLimit }: Props) {
  const [, setTick] = useState(0)

  // atualiza o countdown a cada segundo
  useEffect(() => {
    if (!rateLimit?.resetsAt) return
    const t = setInterval(() => setTick((v) => v + 1), 1000)
    return () => clearInterval(t)
  }, [rateLimit?.resetsAt])

  if (!rateLimit) {
    return (
      <Badge variant="outline" className="gap-1">
        <Clock className="h-3 w-3" />
        Limite 5h: —
      </Badge>
    )
  }

  const rejected = rateLimit.status === 'rejected'
  const countdown = rateLimit.resetsAt
    ? formatCountdown(rateLimit.resetsAt)
    : null

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <div>
          <Badge variant={rejected ? 'destructive' : 'success'} className="gap-1">
            {rejected ? (
              <ShieldAlert className="h-3 w-3" />
            ) : (
              <ShieldCheck className="h-3 w-3" />
            )}
            {rejected ? 'Limite atingido' : 'Limite 5h OK'}
            {countdown && (
              <span className="ml-1 font-mono opacity-80">· {countdown}</span>
            )}
          </Badge>
        </div>
      </TooltipTrigger>
      <TooltipContent>
        <div className="space-y-0.5">
          <div>Status: {rateLimit.status}</div>
          {countdown && <div>Reinicia em {countdown}</div>}
          {rateLimit.isUsingOverage && <div>Usando cota extra</div>}
        </div>
      </TooltipContent>
    </Tooltip>
  )
}
