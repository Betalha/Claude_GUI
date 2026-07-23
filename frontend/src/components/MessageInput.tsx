import { useRef, useState, type KeyboardEvent } from 'react'
import { Send, Loader2, Paperclip, X } from 'lucide-react'
import { Button } from '@/components/ui/button'
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip'
import { FilePicker } from '@/components/FilePicker'
import { cn } from '@/lib/utils'

interface Props {
  onSend: (text: string) => void
  busy: boolean
}

// basename de um caminho (arquivo ou pasta), tolerando / e \ e barra final.
const baseName = (p: string) =>
  p.replace(/[/\\]+$/, '').split(/[/\\]/).pop() || p

export function MessageInput({ onSend, busy }: Props) {
  const [value, setValue] = useState('')
  const [attachments, setAttachments] = useState<string[]>([])
  const [pickerOpen, setPickerOpen] = useState(false)
  const taRef = useRef<HTMLTextAreaElement>(null)

  const addAttachments = (paths: string[]) => {
    setAttachments((prev) => {
      const merged = new Set(prev)
      paths.forEach((p) => merged.add(p))
      return Array.from(merged)
    })
  }

  const removeAttachment = (path: string) =>
    setAttachments((prev) => prev.filter((p) => p !== path))

  const submit = () => {
    if (busy) return
    const t = value.trim()
    if (!t && attachments.length === 0) return

    let text = t
    if (attachments.length) {
      const block =
        'Referências:\n' + attachments.map((p) => '- ' + p).join('\n')
      text = t ? block + '\n\n' + t : block
    }

    onSend(text)
    setValue('')
    setAttachments([])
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

  const canSend = !busy && (value.trim().length > 0 || attachments.length > 0)

  return (
    <div className="shrink-0 border-t border-border bg-card/60 px-4 py-3 backdrop-blur">
      <div className="mx-auto max-w-3xl">
        {attachments.length > 0 && (
          <div className="mb-2 flex flex-wrap gap-1.5">
            {attachments.map((path) => (
              <Tooltip key={path}>
                <TooltipTrigger asChild>
                  <span className="inline-flex max-w-[220px] items-center gap-1 rounded-md border border-border bg-secondary/60 py-0.5 pl-2 pr-1 text-[11px] text-muted-foreground">
                    <Paperclip className="h-3 w-3 shrink-0" />
                    <span className="truncate">{baseName(path)}</span>
                    <button
                      type="button"
                      onClick={() => removeAttachment(path)}
                      aria-label={`Remover ${baseName(path)}`}
                      className="shrink-0 rounded p-0.5 hover:bg-accent hover:text-foreground"
                    >
                      <X className="h-3 w-3" />
                    </button>
                  </span>
                </TooltipTrigger>
                <TooltipContent side="top">
                  <span className="font-mono text-[11px]">{path}</span>
                </TooltipContent>
              </Tooltip>
            ))}
          </div>
        )}

        <div className="flex items-end gap-2">
          <div
            className={cn(
              'flex flex-1 items-end gap-1 rounded-xl border border-border bg-background px-2 py-2 transition-colors focus-within:border-ring focus-within:ring-1 focus-within:ring-ring'
            )}
          >
            <Tooltip>
              <TooltipTrigger asChild>
                <Button
                  variant="ghost"
                  size="iconSm"
                  className="shrink-0"
                  onClick={() => setPickerOpen(true)}
                  disabled={busy}
                  aria-label="Anexar arquivos e pastas"
                >
                  <Paperclip className="h-4 w-4" />
                </Button>
              </TooltipTrigger>
              <TooltipContent side="top">
                Anexar arquivos e pastas
              </TooltipContent>
            </Tooltip>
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
              className="max-h-[200px] flex-1 resize-none bg-transparent py-1 text-sm leading-relaxed outline-none placeholder:text-muted-foreground disabled:opacity-60"
            />
          </div>
          <Button
            size="icon"
            onClick={submit}
            disabled={!canSend}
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
        <p className="mt-1.5 px-1 text-[10px] text-muted-foreground">
          Enter envia · Shift+Enter quebra linha · 📎 aponta arquivos e pastas
        </p>
      </div>

      <FilePicker
        open={pickerOpen}
        onClose={() => setPickerOpen(false)}
        onAdd={addAttachments}
      />
    </div>
  )
}
