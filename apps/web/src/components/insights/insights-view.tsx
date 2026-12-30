"use client"

import { GenderGapCard } from "@/components/insights/gender-gap-card"
import { OutliersCard } from "@/components/insights/outliers-card"
import { OverviewStats } from "@/components/insights/overview-stats"
import { PayRanges } from "@/components/insights/pay-ranges"
import { PayrollBreakdown } from "@/components/insights/payroll-breakdown"
import { PageHeader } from "@/components/layout/page-header"
import { ScopeFilters } from "@/components/layout/scope-filters"
import { Button } from "@/components/ui/button"
import { toScope, useOverview } from "@/hooks/use-insights"
import { useUrlFilters } from "@/hooks/use-url-filters"
import { formatDate } from "@/lib/format"

export function InsightsView() {
  const { filters, setFilters } = useUrlFilters()
  const scope = toScope(filters)
  const { data: overview } = useOverview(scope)

  return (
    <div className="space-y-6">
      <PageHeader
        title="Pay insights"
        description={
          overview
            ? `How ACME pays people, in USD at rates from ${formatDate(overview.ratesAsOf)}.`
            : "How ACME pays people, in USD."
        }
      />
      <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap">
        <ScopeFilters />
        {scope && (
          <Button
            variant="ghost"
            onClick={() =>
              setFilters({ department: null, country: null, level: null })
            }
          >
            Clear filters
          </Button>
        )}
      </div>
      <OverviewStats scope={scope} />
      <div className="grid items-start gap-6 lg:grid-cols-2">
        <PayrollBreakdown scope={scope} />
        <PayRanges scope={scope} />
        <GenderGapCard scope={scope} />
        <OutliersCard scope={scope} />
      </div>
    </div>
  )
}
