import { useEffect, useRef } from 'react'
import { Sparkles } from 'lucide-react'
import { Message } from './Message'
import type { ChatMessage } from '@/lib/types'

interface Props {
  messages: ChatMessage[]
}

export function ChatView({ messages }: Props) {
  const bottomRef = useRef<HTMLDivElement>(null)
  const scrollRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth', block: 'end' })
  }, [messages])

  if (messages.length === 0) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center">
        <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-primary/10">
          <Sparkles className="h-8 w-8 text-primary" />
        </div>
        <div>
          <h2 className="text-lg font-semibold">Converse com o Claude</h2>
          <p className="mt-1 max-w-md text-sm text-muted-foreground">
            Digite uma mensagem abaixo ou execute uma skill pela barra lateral.
            O uso de tokens aparece no topo em tempo real.
          </p>
        </div>
      </div>
    )
  }

  return (
    <div ref={scrollRef} className="flex-1 overflow-y-auto">
      <div className="mx-auto max-w-3xl py-2">
        {messages.map((m) => (
          <Message key={m.id} message={m} />
        ))}
        <div ref={bottomRef} />
      </div>
    </div>
  )
}
