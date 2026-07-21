import { useRef, useState, type KeyboardEvent } from 'react'
import { Send, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

interface Props {
  onSend: (text: string) => void
  busy: boolean
}

export function MessageInput({ onSend, busy }: Props) {
  const [value, setValue] = useState('')
  const taRef = useRef<HTMLTextAreaElement>(null)

  const submit = () => {
    if (busy) return
    const t = value.trim()
    if (!t) return
    onSend(t)
    setValue('')
    if (taRef.current) taRef.current.style.height = 'auto'
  }

  const onKeyDown = (e: KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      submit()
    }
  }

  const autoGrow = () => {
    const ta = taRef.current
    if (!ta) return
    ta.style.height = 'auto'
    ta.style.height = Math.min(ta.scrollHeight, 200) + 'px'
  }

  return (
    <div className="shrink-0 border-t border-border bg-card/60 px-4 py-3 backdrop-blur">
      <div className="mx-auto flex max-w-3xl items-end gap-2">
        <div
          className={cn(
            'flex flex-1 items-end rounded-xl border border-border bg-background px-3 py-2 transition-colors focus-within:border-ring focus-within:ring-1 focus-within:ring-ring'
          )}
        >
          <textarea
            ref={taRef}
            value={value}
            onChange={(e) => {
              setValue(e.target.value)
              autoGrow()
            }}
            onKeyDown={onKeyDown}
            rows={1}
            placeholder={
              busy ? 'Claude está respondendo…' : 'Escreva sua mensagem…'
            }
            disabled={busy}
            className="max-h-[200px] flex-1 resize-none bg-transparent text-sm leading-relaxed outline-none placeholder:text-muted-foreground disabled:opacity-60"
          />
        </div>
        <Button
          size="icon"
          onClick={submit}
          disabled={busy || !value.trim()}
          aria-label="Enviar"
          className="h-11 w-11 rounded-xl"
        >
          {busy ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <Send className="h-4 w-4" />
          )}
        </Button>
      </div>
      <p className="mx-auto mt-1.5 max-w-3xl px-1 text-[10px] text-muted-foreground">
        Enter envia · Shift+Enter quebra linha
      </p>
    </div>
  )
}
