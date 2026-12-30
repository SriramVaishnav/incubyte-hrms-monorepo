import type { ReactNode } from "react"

import { Button } from "@/components/ui/button"

type StateMessageProps = {
  title: string
  description: ReactNode
  action?: ReactNode
}

export function StateMessage({ title, description, action }: StateMessageProps) {
  return (
    <div className="flex flex-col items-center justify-center gap-1 px-6 py-16 text-center">
      <p className="text-sm font-medium">{title}</p>
      <p className="max-w-sm text-sm text-muted-foreground">{description}</p>
      {action && <div className="mt-4">{action}</div>}
    </div>
  )
}

export function ErrorMessage({
  error,
  onRetry,
}: {
  error: Error
  onRetry: () => void
}) {
  return (
    <StateMessage
      title="Could not load this"
      description={error.message}
      action={
        <Button variant="outline" onClick={onRetry}>
          Try again
        </Button>
      }
    />
  )
}
