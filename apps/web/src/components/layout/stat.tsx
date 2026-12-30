import type { ReactNode } from "react"

import { Card } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"

type StatProps = { label: string; value: ReactNode; detail?: ReactNode }

export function Stat({ label, value, detail }: StatProps) {
  return (
    <Card className="gap-1 px-5 py-4">
      <p className="text-sm text-muted-foreground">{label}</p>
      <div className="text-2xl font-semibold tracking-tight">
        {value ?? <Skeleton className="my-1 h-6 w-28" />}
      </div>
      <div className="min-h-4 text-xs text-muted-foreground">{detail}</div>
    </Card>
  )
}
