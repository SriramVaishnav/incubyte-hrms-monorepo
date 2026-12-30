"use client"

import { Bar, BarChart, CartesianGrid, XAxis, YAxis } from "recharts"

import { InsightCard } from "@/components/insights/insight-card"
import {
  ChartContainer,
  ChartLegend,
  ChartLegendContent,
  ChartTooltip,
  ChartTooltipContent,
  type ChartConfig,
} from "@/components/ui/chart"
import { useGenderGap } from "@/hooks/use-insights"
import { formatCompactUsd, formatCount, formatPercent } from "@/lib/format"
import type { GenderGap } from "@/lib/types"

const chartConfig = {
  womenMedianUsd: { label: "Women", color: "var(--chart-1)" },
  menMedianUsd: { label: "Men", color: "var(--chart-2)" },
} satisfies ChartConfig

function describeGap(gap: number | null) {
  if (gap === null) {
    return { value: "–", detail: "Not enough people to compare" }
  }
  const direction = gap >= 0 ? "less" : "more"
  return {
    value: formatPercent(Math.abs(gap)),
    detail: `Women earn ${direction} than men`,
  }
}

function GapFigure({ label, gap }: { label: string; gap: number | null }) {
  const { value, detail } = describeGap(gap)
  return (
    <div>
      <p className="text-sm text-muted-foreground">{label}</p>
      <p className="mt-1 text-2xl font-semibold tracking-tight">{value}</p>
      <p className="text-xs text-muted-foreground">{detail}</p>
    </div>
  )
}

function GenderGapContent({ gap }: { gap: GenderGap }) {
  return (
    <div className="space-y-6">
      <div className="grid grid-cols-2 gap-4">
        <GapFigure label="Overall median" gap={gap.rawGapPercent} />
        <GapFigure label="Like for like" gap={gap.adjustedGapPercent} />
      </div>
      <ChartContainer config={chartConfig} className="aspect-auto h-56 w-full">
        <BarChart data={gap.levels} barGap={2} margin={{ left: 0, right: 0 }}>
          <CartesianGrid vertical={false} />
          <XAxis
            dataKey="label"
            tickLine={false}
            axisLine={false}
            interval={0}
            tickFormatter={(label: string) =>
              label === "Vice President" ? "VP" : label.slice(0, 9)
            }
          />
          <YAxis
            width={48}
            tickLine={false}
            axisLine={false}
            tickFormatter={formatCompactUsd}
          />
          <ChartTooltip
            content={
              <ChartTooltipContent
                formatter={(amount, name) => (
                  <span className="flex w-full justify-between gap-4 tabular-nums">
                    <span className="text-muted-foreground">
                      {chartConfig[name as keyof typeof chartConfig].label}
                    </span>
                    {formatCompactUsd(Number(amount))}
                  </span>
                )}
              />
            }
          />
          <ChartLegend content={<ChartLegendContent />} />
          <Bar
            dataKey="womenMedianUsd"
            fill="var(--color-womenMedianUsd)"
            radius={[4, 4, 0, 0]}
            maxBarSize={20}
            isAnimationActive={false}
          />
          <Bar
            dataKey="menMedianUsd"
            fill="var(--color-menMedianUsd)"
            radius={[4, 4, 0, 0]}
            maxBarSize={20}
            isAnimationActive={false}
          />
        </BarChart>
      </ChartContainer>
      <p className="text-xs text-muted-foreground">
        Like for like compares people with the same country, department and
        level. It covers {formatCount(gap.comparedPeople)} of{" "}
        {formatCount(gap.womenCount + gap.menCount)} people, in groups with at
        least three women and three men.
      </p>
    </div>
  )
}

export function GenderGapCard({ scope }: { scope: string }) {
  return (
    <InsightCard
      title="Gender pay gap"
      description="Median salary of women compared with men"
      query={useGenderGap(scope)}
    >
      {(gap) => <GenderGapContent gap={gap} />}
    </InsightCard>
  )
}
