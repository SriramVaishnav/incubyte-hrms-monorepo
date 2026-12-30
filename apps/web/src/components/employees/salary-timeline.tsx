import { Badge } from "@/components/ui/badge"
import {
  formatDate,
  formatMoney,
  formatSignedPercent,
  reasonLabels,
  todayIso,
} from "@/lib/format"
import { OPTIMISTIC_RECORD_ID } from "@/lib/employee-cache"
import type { SalaryRecord } from "@/lib/types"
import { cn } from "@/lib/utils"

function describeAuthor(record: SalaryRecord) {
  if (record.id === OPTIMISTIC_RECORD_ID) {
    return " · Saving"
  }
  return record.changedBy ? ` · ${record.changedBy}` : ""
}

export function SalaryTimeline({ history }: { history: SalaryRecord[] }) {
  const today = todayIso()

  return (
    <ol className="divide-y">
      {history.map((record) => (
        <li
          key={record.id}
          className="flex items-start justify-between gap-4 px-6 py-4"
        >
          <div className="min-w-0">
            <p className="flex flex-wrap items-center gap-2 text-sm font-medium">
              {reasonLabels[record.reason]}
              {record.isCurrent && <Badge>Current</Badge>}
              {record.effectiveFrom > today && (
                <Badge variant="outline">Scheduled</Badge>
              )}
            </p>
            <p className="mt-0.5 text-xs text-muted-foreground">
              {formatDate(record.effectiveFrom)}
              {describeAuthor(record)}
            </p>
            {record.note && (
              <p className="mt-1 text-sm wrap-break-word text-muted-foreground">
                {record.note}
              </p>
            )}
          </div>
          <div className="text-right tabular-nums">
            <p
              className={cn("text-sm", record.isCurrent && "font-medium")}
            >
              {formatMoney(
                record.annualAmountMinor,
                record.currencyCode,
                record.minorUnitDigits
              )}
            </p>
            {record.changePercent !== null && (
              <p className="text-xs text-muted-foreground">
                {formatSignedPercent(record.changePercent)}
              </p>
            )}
          </div>
        </li>
      ))}
    </ol>
  )
}
