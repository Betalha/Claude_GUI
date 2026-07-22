import { useCallback, useEffect, useState } from 'react'
import { ChevronUp, Folder, FolderOpen, Loader2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { BrowseDirectory, type DirListing } from '@/lib/bridge'

interface Props {
  open: boolean
  onClose: () => void
  onSelect: (dir: string) => void
}

/**
 * Seletor de pastas server-side. No modo navegador não existe diálogo nativo,
 * então a navegação é feita pelo backend (BrowseDirectory) — o que também
 * garante que os caminhos escolhidos existam do ponto de vista do processo que
 * roda o Claude, e não do cliente.
 */
export function FolderPicker({ open, onClose, onSelect }: Props) {
  const [listing, setListing] = useState<DirListing | null>(null)
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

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
  const join = (dir: string) =>
    listing!.path.endsWith(sep) ? listing!.path + dir : listing!.path + sep + dir

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4"
      onClick={onClose}
    >
      <div
        className="flex max-h-[70vh] w-full max-w-lg flex-col overflow-hidden rounded-lg border border-border bg-card shadow-lg"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center gap-2 border-b border-border px-4 py-3">
          <FolderOpen className="h-4 w-4 text-primary" />
          <span className="text-sm font-semibold">Selecionar pasta de skills</span>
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
          ) : listing?.dirs.length === 0 ? (
            <p className="px-2 py-6 text-xs text-muted-foreground">
              Nenhuma subpasta aqui. Use "Usar esta pasta" para escolher a atual.
            </p>
          ) : (
            <div className="flex flex-col gap-0.5">
              {listing?.dirs.map((dir) => (
                <Button
                  key={dir}
                  variant="ghost"
                  size="sm"
                  className="w-full justify-start font-normal"
                  onDoubleClick={() => navigate(join(dir))}
                  onClick={() => navigate(join(dir))}
                >
                  <Folder className="h-3.5 w-3.5 text-muted-foreground" />
                  <span className="truncate">{dir}</span>
                </Button>
              ))}
            </div>
          )}
        </ScrollArea>

        <div className="flex justify-end gap-2 border-t border-border px-4 py-3">
          <Button variant="ghost" size="sm" onClick={onClose}>
            Cancelar
          </Button>
          <Button
            size="sm"
            disabled={!listing || loading}
            onClick={() => {
              if (!listing) return
              onSelect(listing.path)
              onClose()
            }}
          >
            Usar esta pasta
          </Button>
        </div>
      </div>
    </div>
  )
}
