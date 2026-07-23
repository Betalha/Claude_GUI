import { useCallback, useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import { Check, ChevronUp, File, Folder, FolderOpen, Loader2, Plus } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { BrowseDirectory, type DirListing } from '@/lib/bridge'

interface Props {
  open: boolean
  onClose: () => void
  onAdd: (paths: string[]) => void
}

/**
 * Seletor de arquivos e pastas do chat. Navega o filesystem pelo backend
 * (BrowseDirectory) — o que garante que os caminhos escolhidos existam do ponto
 * de vista do processo que roda o Claude. A seleção é múltipla e persiste
 * enquanto se navega entre pastas; ao confirmar, devolve os caminhos absolutos.
 */
export function FilePicker({ open, onClose, onAdd }: Props) {
  const [listing, setListing] = useState<DirListing | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [selected, setSelected] = useState<Set<string>>(new Set())

  const navigate = useCallback(async (path: string) => {
    setLoading(true)
    setError('')
    try {
      setListing(await BrowseDirectory(path))
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [])

  // ao abrir, começa na home (caminho vazio = home, resolvido no backend)
  useEffect(() => {
    if (open && !listing) navigate('')
  }, [open, listing, navigate])

  useEffect(() => {
    if (!open) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [open, onClose])

  if (!open) return null

  const sep = listing?.path.includes('\\') ? '\\' : '/'
  const join = (name: string) =>
    listing!.path.endsWith(sep) ? listing!.path + name : listing!.path + sep + name

  const toggle = (path: string) => {
    setSelected((prev) => {
      const next = new Set(prev)
      if (next.has(path)) next.delete(path)
      else next.add(path)
      return next
    })
  }

  const confirm = () => {
    if (selected.size === 0) return
    onAdd(Array.from(selected))
    setSelected(new Set())
    onClose()
  }

  const empty =
    listing && listing.dirs.length === 0 && listing.files.length === 0

  // Renderiza no body via portal: o container do MessageInput usa backdrop-blur,
  // e um ancestral com backdrop-filter faz `position: fixed` se referenciar a ele
  // (a barra de input, curta) em vez da viewport — cortando o modal.
  return createPortal(
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
      onClick={onClose}
    >
      <div
        className="flex max-h-[85vh] min-h-[24rem] w-full max-w-2xl flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 border-b border-border px-4 py-3">
          <FolderOpen className="h-4 w-4 text-primary" />
          <span className="text-sm font-semibold">Adicionar arquivos e pastas</span>
        </div>

        <div className="flex items-center gap-2 border-b border-border px-3 py-2">
          <Button
            variant="ghost"
            size="iconSm"
            disabled={!listing?.parent || loading}
            onClick={() => listing?.parent && navigate(listing.parent)}
            title="Nível acima"
          >
            <ChevronUp className="h-4 w-4" />
          </Button>
          <span className="flex-1 truncate rounded bg-secondary/50 px-2 py-1 font-mono text-[11px] text-muted-foreground">
            {listing?.path ?? '...'}
          </span>
        </div>

        <ScrollArea className="min-h-0 flex-1 px-2 py-2">
          {loading ? (
            <div className="flex items-center justify-center gap-2 py-8 text-xs text-muted-foreground">
              <Loader2 className="h-4 w-4 animate-spin" />
              Carregando...
            </div>
          ) : error ? (
            <p className="px-2 py-6 text-xs text-destructive">{error}</p>
          ) : empty ? (
            <p className="px-2 py-6 text-xs text-muted-foreground">Pasta vazia.</p>
          ) : (
            <div className="flex flex-col gap-0.5">
              {listing?.dirs.map((dir) => {
                const path = join(dir)
                const sel = selected.has(path)
                return (
                  <div key={'d:' + dir} className="flex items-center gap-1">
                    <Button
                      variant="ghost"
                      size="sm"
                      className="min-w-0 flex-1 justify-start font-normal"
                      onClick={() => navigate(path)}
                    >
                      <Folder className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                      <span className="truncate">{dir}</span>
                    </Button>
                    <Button
                      variant={sel ? 'secondary' : 'ghost'}
                      size="iconSm"
                      className="shrink-0"
                      title={sel ? 'Remover pasta da seleção' : 'Adicionar esta pasta'}
                      onClick={() => toggle(path)}
                    >
                      {sel ? (
                        <Check className="h-3.5 w-3.5 text-primary" />
                      ) : (
                        <Plus className="h-3.5 w-3.5" />
                      )}
                    </Button>
                  </div>
                )
              })}
              {listing?.files.map((file) => {
                const path = join(file)
                const sel = selected.has(path)
                return (
                  <Button
                    key={'f:' + file}
                    variant={sel ? 'secondary' : 'ghost'}
                    size="sm"
                    className="w-full justify-start font-normal"
                    onClick={() => toggle(path)}
                  >
                    {sel ? (
                      <Check className="h-3.5 w-3.5 shrink-0 text-primary" />
                    ) : (
                      <File className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                    )}
                    <span className="truncate">{file}</span>
                  </Button>
                )
              })}
            </div>
          )}
        </ScrollArea>

        <div className="flex items-center justify-between gap-2 border-t border-border px-4 py-3">
          <span className="text-xs text-muted-foreground">
            {selected.size} selecionado(s)
          </span>
          <div className="flex gap-2">
            <Button variant="ghost" size="sm" onClick={onClose}>
              Cancelar
            </Button>
            <Button size="sm" disabled={selected.size === 0} onClick={confirm}>
              Adicionar
            </Button>
          </div>
        </div>
      </div>
    </div>,
    document.body
  )
}
