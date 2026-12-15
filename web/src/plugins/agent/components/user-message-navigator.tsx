interface UserMessageNavigatorProps {
  messageIndexes: number[]
  onNavigate: (messageIndex: number) => void
}

export function UserMessageNavigator({ messageIndexes, onNavigate }: UserMessageNavigatorProps) {
  if (messageIndexes.length === 0) return null

  return (
    <nav
      aria-label="用户消息进度"
      className="operations-message-progress absolute top-1/2 right-3 z-20 hidden max-h-[58%] -translate-y-1/2 flex-col items-center gap-2 overflow-y-auto rounded-full border px-2 py-3 shadow-sm lg:flex"
    >
      {messageIndexes.map((messageIndex, index) => (
        <button
          key={messageIndex}
          type="button"
          aria-label={`定位到第 ${index + 1} 条用户消息`}
          className="group flex size-6 shrink-0 items-center justify-center rounded-full focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          onClick={() => onNavigate(messageIndex)}
        >
          <span className="size-2.5 rounded-full border border-foreground/20 bg-foreground/30 transition-[transform,background-color] duration-200 group-hover:scale-125 group-hover:bg-primary group-focus-visible:scale-125 group-focus-visible:bg-primary motion-reduce:transition-none" />
        </button>
      ))}
    </nav>
  )
}
