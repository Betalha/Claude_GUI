import { AlertTriangle } from 'lucide-react'
import { TooltipProvider } from '@/components/ui/tooltip'
import { TopBar } from '@/components/TopBar'
import { SkillSidebar } from '@/components/SkillSidebar'
import { ChatView } from '@/components/ChatView'
import { MessageInput } from '@/components/MessageInput'
import { useClaude } from '@/hooks/useClaude'
import { useTheme } from '@/hooks/useTheme'

function App() {
  const { theme, toggle } = useTheme()
  const {
    messages,
    skills,
    usage,
    rateLimit,
    state,
    model,
    cliStatus,
    send,
    runSkill,
    changeModel,
    newConversation,
  } = useClaude()

  const busy = state === 'running'

  return (
    <TooltipProvider delayDuration={300}>
      <div className="flex h-screen w-screen flex-col overflow-hidden bg-background text-foreground">
        <TopBar
          usage={usage}
          rateLimit={rateLimit}
          model={model}
          onModelChange={changeModel}
          theme={theme}
          onToggleTheme={toggle}
          disabled={busy}
        />

        {cliStatus && !cliStatus.available && (
          <div className="flex items-center gap-2 border-b border-destructive/40 bg-destructive/10 px-4 py-2 text-xs text-destructive">
            <AlertTriangle className="h-4 w-4 shrink-0" />
            Claude CLI não encontrado no PATH. {cliStatus.error}
          </div>
        )}

        <div className="flex min-h-0 flex-1">
          <SkillSidebar
            skills={skills}
            onRunSkill={runSkill}
            onNewConversation={newConversation}
            disabled={busy}
          />

          <main className="flex min-w-0 flex-1 flex-col">
            <ChatView messages={messages} />
            <MessageInput onSend={send} busy={busy} />
          </main>
        </div>
      </div>
    </TooltipProvider>
  )
}

export default App
