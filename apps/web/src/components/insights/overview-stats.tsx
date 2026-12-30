"use client"

import { Stat } from "@/components/layout/stat"
import { ErrorMessage } from "@/components/layout/state-message"
import { Card } from "@/components/ui/card"
import { useOverview } from "@/hooks/use-insights"
import {
  formatCompactUsd,
  formatCount,
  formatPercent,
  formatUsd,
} from "@/lib/format"

export function OverviewStats({ scope }: { scope: string }) {
  const { data, error, refetch } = useOverview(scope)

  if (error && !data) {
    return (
      <Card>
        <ErrorMessage error={error} onRetry={refetch} />
      </Card>
    )
  }

  return (
    <div className="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
      <Stat
        label="Annual payroll"
        value={data && formatCompactUsd(data.payrollUsd)}
        detail="Base salary, in USD"
      />
      <Stat
        label="People"
        value={data && formatCount(data.headcount)}
        detail="Active employees"
      />
      <Stat
        label="Median salary"
        value={data && formatUsd(data.medianUsd)}
        detail={data && `Average ${formatUsd(data.averageUsd)}`}
      />
      <Stat
        label="Median raise"
        value={data && formatPercent(data.medianRaisePercent)}
        detail={
          data && `${formatCount(data.recentRaises)} raises in 12 months`
        }
      />
    </div>
  )
}
