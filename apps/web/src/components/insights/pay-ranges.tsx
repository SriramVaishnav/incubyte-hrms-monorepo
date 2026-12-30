"use client"

import { InsightCard } from "@/components/insights/insight-card"
import { StateMessage } from "@/components/layout/state-message"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useBreakdown } from "@/hooks/use-insights"
import { formatCompactUsd, formatCount } from "@/lib/format"
import type { PayGroup } from "@/lib/types"

function RangeBar({ group, highest }: { group: PayGroup; highest: number }) {
  const position = (amount: number) => `${(amount / highest) * 100}%`
  const span = (from: number, to: number) => ({
    left: position(from),
    width: position(to - from),
  })

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          type="button"
          aria-label={`${group.label}: median ${formatCompactUsd(group.medianUsd)}, middle half ${formatCompactUsd(group.p25Usd)} to ${formatCompactUsd(group.p75Usd)}`}
          className="relative h-8 w-full rounded-sm outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <span
            className="absolute top-1/2 h-0.5 -translate-y-1/2 bg-chart-1/35"
            style={span(group.p10Usd, group.p90Usd)}
          />
          <span
            className="absolute top-1/2 h-3 -translate-y-1/2 rounded-sm bg-chart-1"
            style={span(group.p25Usd, group.p75Usd)}
          />
          <span
            className="absolute top-1/2 h-5 w-1 -translate-1/2 rounded-full bg-foreground ring-2 ring-card"
            style={{ left: position(group.medianUsd) }}
          />
        </button>
      </TooltipTrigger>
      <TooltipContent>
        <div className="tabular-nums">
          <p className="font-medium">
            {group.label}, {formatCount(group.headcount)} people
          </p>
          <p>Median {formatCompactUsd(group.medianUsd)}</p>
          <p>
            Middle half {formatCompactUsd(group.p25Usd)} to{" "}
            {formatCompactUsd(group.p75Usd)}
          </p>
          <p>
            10th to 90th percentile {formatCompactUsd(group.p10Usd)} to{" "}
            {formatCompactUsd(group.p90Usd)}
          </p>
        </div>
      </TooltipContent>
    </Tooltip>
  )
}

export function PayRanges({ scope }: { scope: string }) {
  const query = useBreakdown("level", scope)

  return (
    <InsightCard
      title="Pay range by level"
      description="Bar: middle half of salaries. Line: 10th to 90th percentile. Mark: median."
      query={query}
    >
      {(groups) => {
        if (groups.length === 0) {
          return (
            <StateMessage
              title="Nobody matches"
              description="Choose a wider department, country or level."
            />
          )
        }
        const highest = Math.max(...groups.map(({ p90Usd }) => p90Usd))
        return (
          <ul className="flex h-full flex-col justify-between gap-2">
            {groups.map((group) => (
              <li
                key={group.key}
                className="grid grid-cols-[6.5rem_1fr_3.5rem] items-center gap-3 text-sm"
              >
                <span className="truncate font-medium">{group.label}</span>
                <RangeBar group={group} highest={highest} />
                <span className="text-right text-muted-foreground tabular-nums">
                  {formatCompactUsd(group.medianUsd)}
                </span>
              </li>
            ))}
          </ul>
        )
      }}
    </InsightCard>
  )
}
