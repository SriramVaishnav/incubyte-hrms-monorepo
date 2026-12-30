import { formatMoney, formatUsd } from "@/lib/format"
import type { Employee } from "@/lib/types"

export function SalaryAmount({ employee }: { employee: Employee }) {
  const { annualAmountMinor, annualAmountUsd, currencyCode, minorUnitDigits } =
    employee

  if (annualAmountMinor === null) {
    return <span className="text-muted-foreground">Not set</span>
  }
  return (
    <div className="tabular-nums">
      <p className="font-medium">
        {formatMoney(annualAmountMinor, currencyCode, minorUnitDigits)}
      </p>
      {currencyCode !== "USD" && annualAmountUsd !== null && (
        <p className="text-xs text-muted-foreground">
          {formatUsd(annualAmountUsd)}
        </p>
      )}
    </div>
  )
}
