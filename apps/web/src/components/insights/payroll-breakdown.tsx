"use client"

import { useState } from "react"
import Link from "next/link"

import { InsightCard } from "@/components/insights/insight-card"
import { StateMessage } from "@/components/layout/state-message"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useBreakdown } from "@/hooks/use-insights"
import { formatCompactUsd, formatCount, formatPercent } from "@/lib/format"
import type { BreakdownDimension, PayGroup } from "@/lib/types"

const DIMENSIONS: { value: BreakdownDimension; label: string }[] = [
  { value: "country", label: "Country" },
  { value: "department", label: "Department" },
  { value: "level", label: "Level" },
]

function PayrollBars({
  groups,
  hrefFor,
}: {
  groups: PayGroup[]
  hrefFor: (group: PayGroup) => string
}) {
  const ranked = groups.toSorted((a, b) => b.payrollUsd - a.payrollUsd)
  const largest = ranked[0].payrollUsd
  const total = ranked.reduce((sum, { payrollUsd }) => sum + payrollUsd, 0)

  return (
    <ul className="space-y-1">
      {ranked.map((group) => (
        <li key={group.key}>
          <Link
            href={hrefFor(group)}
            className="group -mx-2 block rounded-md px-2 py-1.5 outline-none hover:bg-muted focus-visible:ring-2 focus-visible:ring-ring"
          >
            <div className="flex items-baseline justify-between gap-3 text-sm">
              <span className="truncate font-medium">{group.label}</span>
              <span className="shrink-0 text-muted-foreground tabular-nums">
                {formatCount(group.headcount)} people ·{" "}
                {formatPercent((group.payrollUsd / total) * 100)} ·{" "}
                <span className="font-medium text-foreground">
                  {formatCompactUsd(group.payrollUsd)}
                </span>
              </span>
            </div>
            <div className="mt-1.5 h-2 rounded-sm bg-muted group-hover:bg-background">
              <div
                className="h-full rounded-r-sm bg-chart-1 transition-[width] duration-300"
                style={{ width: `${(group.payrollUsd / largest) * 100}%` }}
              />
            </div>
          </Link>
        </li>
      ))}
    </ul>
  )
}

export function PayrollBreakdown({ scope }: { scope: string }) {
  const [dimension, setDimension] = useState<BreakdownDimension>("country")
  const query = useBreakdown(dimension, scope)

  function hrefFor(group: PayGroup) {
    const filters = new URLSearchParams(scope)
    filters.set(dimension, group.key.trim())
    return `/employees?${filters}`
  }

  return (
    <InsightCard
      title="Where payroll goes"
      description="Select a row to see the people behind it"
      query={query}
      action={
        <Tabs
          className="max-sm:mt-3"
          value={dimension}
          onValueChange={(value) => setDimension(value as BreakdownDimension)}
        >
          <TabsList>
            {DIMENSIONS.map(({ value, label }) => (
              <TabsTrigger key={value} value={value}>
                {label}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>
      }
    >
      {(groups) =>
        groups.length > 0 ? (
          <PayrollBars groups={groups} hrefFor={hrefFor} />
        ) : (
          <StateMessage
            title="Nobody matches"
            description="Choose a wider department, country or level."
          />
        )
      }
    </InsightCard>
  )
}
