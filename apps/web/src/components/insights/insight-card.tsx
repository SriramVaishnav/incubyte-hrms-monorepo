import type { ReactNode } from "react"
import type { UseQueryResult } from "@tanstack/react-query"

import { ErrorMessage } from "@/components/layout/state-message"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { cn } from "@/lib/utils"

type InsightCardProps<Result> = {
  title: string
  description: string
  action?: ReactNode
  query: UseQueryResult<Result>
  className?: string
  children: (data: Result) => ReactNode
}

export function InsightCard<Result>({
  title,
  description,
  action,
  query,
  className,
  children,
}: InsightCardProps<Result>) {
  const { data, error, refetch, isPlaceholderData } = query

  function renderContent() {
    if (data !== undefined) {
      return children(data)
    }
    if (error) {
      return <ErrorMessage error={error} onRetry={refetch} />
    }
    return <Skeleton className="h-64" />
  }

  return (
    <Card className={className}>
      <CardHeader className="max-sm:grid-cols-1!">
        <CardTitle>{title}</CardTitle>
        <CardDescription>{description}</CardDescription>
        {action && (
          <CardAction className="max-sm:col-start-1 max-sm:row-span-1 max-sm:row-start-3 max-sm:justify-self-start">
            {action}
          </CardAction>
        )}
      </CardHeader>
      <CardContent
        className={cn("flex-1 transition-opacity", isPlaceholderData && "opacity-60")}
      >
        {renderContent()}
      </CardContent>
    </Card>
  )
}
