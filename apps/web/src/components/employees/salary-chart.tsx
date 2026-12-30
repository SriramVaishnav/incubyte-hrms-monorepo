"use client"

import { CartesianGrid, Line, LineChart, XAxis, YAxis } from "recharts"

import {
  ChartContainer,
  ChartTooltip,
  type ChartConfig,
} from "@/components/ui/chart"
import { formatDate, formatMoney } from "@/lib/format"
import type { SalaryRecord } from "@/lib/types"

const chartConfig = {
  amount: { label: "Annual salary", color: "var(--chart-1)" },
} satisfies ChartConfig

const compactNumber = new Intl.NumberFormat("en-US", {
  notation: "compact",
  maximumFractionDigits: 1,
})

function toTimestamp(isoDate: string) {
  return new Date(`${isoDate}T00:00:00Z`).getTime()
}

type SalaryChartProps = { history: SalaryRecord[]; lastDay: string }

export function SalaryChart({ history, lastDay }: SalaryChartProps) {
  const points = history
    .toReversed()
    .filter(({ effectiveFrom }) => effectiveFrom <= lastDay)
    .map((record) => ({
      time: toTimestamp(record.effectiveFrom),
      amount: record.annualAmountMinor / 10 ** record.minorUnitDigits,
      record,
    }))
  const latest = points.at(-1)
  if (!latest) {
    return null
  }
  const data = [...points, { ...latest, time: toTimestamp(lastDay) }]

  return (
    <ChartContainer config={chartConfig} className="aspect-auto h-56 w-full">
      <LineChart data={data} margin={{ top: 8, right: 8, left: 0 }}>
        <CartesianGrid vertical={false} />
        <XAxis
          dataKey="time"
          type="number"
          scale="time"
          domain={["dataMin", "dataMax"]}
          tickLine={false}
          axisLine={false}
          tickMargin={8}
          minTickGap={48}
          tickFormatter={(time: number) =>
            String(new Date(time).getUTCFullYear())
          }
        />
        <YAxis
          width={52}
          tickLine={false}
          axisLine={false}
          domain={["auto", "auto"]}
          tickFormatter={(amount: number) => compactNumber.format(amount)}
        />
        <ChartTooltip
          content={({ active, payload }) => {
            const record: SalaryRecord | undefined = payload?.[0]?.payload.record
            if (!active || !record) {
              return null
            }
            return (
              <div className="rounded-md border bg-popover px-3 py-2 text-xs shadow-md">
                <p className="font-medium tabular-nums">
                  {formatMoney(
                    record.annualAmountMinor,
                    record.currencyCode,
                    record.minorUnitDigits
                  )}
                </p>
                <p className="text-muted-foreground">
                  From {formatDate(record.effectiveFrom)}
                </p>
              </div>
            )
          }}
        />
        <Line
          dataKey="amount"
          type="stepAfter"
          stroke="var(--color-amount)"
          strokeWidth={2}
          dot={false}
          activeDot={{ r: 5 }}
          isAnimationActive={false}
        />
      </LineChart>
    </ChartContainer>
  )
}
