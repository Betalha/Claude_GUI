import { useState } from 'react'
import { ChevronRight, Terminal, Check } from 'lucide-react'
import { cn } from '@/lib/utils'
import type { ToolCall } from '@/lib/types'

export function ToolBlock({ tool }: { tool: ToolCall }) {
  const [open, setOpen] = useState(false)
  const done = tool.result !== undefined

  const inputStr =
    typeof tool.input === 'string'
      ? tool.input
      : JSON.stringify(tool.input, null, 2)

  return (
    <div className="my-1.5 overflow-hidden rounded-md border border-border bg-muted/40 text-xs">
      <button
        onClick={() => setOpen((o) => !o)}
        className="flex w-full items-center gap-2 px-2.5 py-1.5 text-left transition-colors hover:bg-muted"
      >
        <ChevronRight
          className={cn(
            'h-3.5 w-3.5 shrink-0 text-muted-foreground transition-transform',
            open && 'rotate-90'
          )}
        />
        <Terminal className="h-3.5 w-3.5 shrink-0 text-primary" />
        <span className="font-mono font-medium">{tool.name}</span>
        {done ? (
          <Check className="ml-auto h-3.5 w-3.5 text-success" />
        ) : (
          <span className="ml-auto text-[10px] text-muted-foreground">
            executando…
          </span>
        )}
      </button>
      {open && (
        <div className="border-t border-border px-3 py-2">
          <div className="mb-1 text-[10px] font-semibold uppercase text-muted-foreground">
            Entrada
          </div>
          <pre className="mb-2 max-h-48 overflow-auto whitespace-pre-wrap break-words font-mono text-[11px]">
            {inputStr}
          </pre>
          {done && tool.result && (
            <>
              <div className="mb-1 text-[10px] font-semibold uppercase text-muted-foreground">
                Resultado
              </div>
              <pre className="max-h-64 overflow-auto whitespace-pre-wrap break-words font-mono text-[11px] text-muted-foreground">
                {tool.result}
              </pre>
            </>
          )}
        </div>
      )}
    </div>
  )
}
