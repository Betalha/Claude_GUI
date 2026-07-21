import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'
import { User, Sparkles, Zap } from 'lucide-react'
import { cn } from '@/lib/utils'
import { ToolBlock } from './ToolBlock'
import type { ChatMessage } from '@/lib/types'

export function Message({ message }: { message: ChatMessage }) {
  const isUser = message.role === 'user'

  return (
    <div
      className={cn(
        'flex gap-3 px-4 py-3',
        isUser ? 'justify-end' : 'justify-start'
      )}
    >
      {!isUser && (
        <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-primary/15">
          <Sparkles className="h-4 w-4 text-primary" />
        </div>
      )}

      <div
        className={cn(
          'max-w-[80%] rounded-2xl px-4 py-2.5',
          isUser
            ? 'bg-primary text-primary-foreground'
            : 'bg-card border border-border'
        )}
      >
        {message.isSkill && (
          <div className="mb-1 flex items-center gap-1.5 text-xs opacity-90">
            <Zap className="h-3.5 w-3.5" />
            <span className="font-medium">skill: {message.skillName}</span>
          </div>
        )}

        {message.tools.map((tool) => (
          <ToolBlock key={tool.id} tool={tool} />
        ))}

        {message.text &&
          (isUser ? (
            <p className="whitespace-pre-wrap break-words text-sm">
              {message.text}
            </p>
          ) : (
            <div className="markdown-body">
              <ReactMarkdown remarkPlugins={[remarkGfm]}>
                {message.text}
              </ReactMarkdown>
            </div>
          ))}

        {message.streaming && !message.text && message.tools.length === 0 && (
          <div className="flex items-center gap-1 py-1">
            <span className="typing-dot h-2 w-2 rounded-full bg-muted-foreground" />
            <span
              className="typing-dot h-2 w-2 rounded-full bg-muted-foreground"
              style={{ animationDelay: '0.2s' }}
            />
            <span
              className="typing-dot h-2 w-2 rounded-full bg-muted-foreground"
              style={{ animationDelay: '0.4s' }}
            />
          </div>
        )}
      </div>

      {isUser && (
        <div className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full bg-secondary">
          <User className="h-4 w-4 text-secondary-foreground" />
        </div>
      )}
    </div>
  )
}
