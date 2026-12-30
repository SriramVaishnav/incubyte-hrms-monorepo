"use client"

import { useState } from "react"
import { TrendingDownIcon, TrendingUpIcon } from "lucide-react"
import Link from "next/link"

import { InsightCard } from "@/components/insights/insight-card"
import { StateMessage } from "@/components/layout/state-message"
import { Button } from "@/components/ui/button"
import { useOutliers } from "@/hooks/use-insights"
import { formatCompactUsd, formatPercent } from "@/lib/format"
import type { Outlier } from "@/lib/types"

const PREVIEW_COUNT = 7

function OutlierRow({ outlier }: { outlier: Outlier }) {
  const isUnderpaid = outlier.ratio < 1
  const DirectionIcon = isUnderpaid ? TrendingDownIcon : TrendingUpIcon

  return (
    <li>
      <Link
        href={`/employees/${outlier.employeeId}`}
        className="-mx-2 flex items-center justify-between gap-4 rounded-md px-2 py-2 outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
      >
        <div className="min-w-0">
          <p className="truncate text-sm font-medium">{outlier.fullName}</p>
          <p className="truncate text-xs text-muted-foreground">
            {outlier.jobTitle} · {outlier.countryName}
          </p>
        </div>
        <div className="shrink-0 text-right">
          <p className="flex items-center justify-end gap-1.5 text-sm tabular-nums">
            <DirectionIcon className="size-3.5 text-muted-foreground" />
            {formatPercent(Math.abs(outlier.ratio - 1) * 100)}{" "}
            {isUnderpaid ? "below" : "above"}
          </p>
          <p className="text-xs text-muted-foreground tabular-nums">
            {formatCompactUsd(outlier.amountUsd)} vs{" "}
            {formatCompactUsd(outlier.peerMedianUsd)}
          </p>
        </div>
      </Link>
    </li>
  )
}

export function OutliersCard({ scope }: { scope: string }) {
  const [isExpanded, setIsExpanded] = useState(false)

  return (
    <InsightCard
      title="Pay worth reviewing"
      description="At least 25% below or 35% above the median of close peers"
      query={useOutliers(scope)}
    >
      {(outliers) =>
        outliers.length === 0 ? (
          <StateMessage
            title="Nothing stands out"
            description="Everyone here is paid close to their peers, or has too few peers to compare."
          />
        ) : (
          <>
            <ul className="max-h-112 overflow-y-auto px-2">
              {outliers
                .slice(0, isExpanded ? undefined : PREVIEW_COUNT)
                .map((outlier) => (
                  <OutlierRow key={outlier.employeeId} outlier={outlier} />
                ))}
            </ul>
            {outliers.length > PREVIEW_COUNT && (
              <Button
                variant="ghost"
                className="mt-2 w-full"
                onClick={() => setIsExpanded(!isExpanded)}
              >
                {isExpanded ? "Show fewer" : `Show top ${outliers.length}`}
              </Button>
            )}
          </>
        )
      }
    </InsightCard>
  )
}
