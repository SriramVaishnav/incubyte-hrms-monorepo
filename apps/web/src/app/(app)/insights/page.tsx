import { Suspense } from "react"
import type { Metadata } from "next"

import { InsightsView } from "@/components/insights/insights-view"

export const metadata: Metadata = { title: "Insights" }

export default function InsightsPage() {
  return (
    <Suspense>
      <InsightsView />
    </Suspense>
  )
}
