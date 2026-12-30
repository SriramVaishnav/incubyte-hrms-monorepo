"use client"

import { keepPreviousData, useQuery } from "@tanstack/react-query"

import { apiRequest } from "@/lib/api-client"
import type {
  BreakdownDimension,
  GenderGap,
  Outlier,
  Overview,
  PayGroup,
} from "@/lib/types"

const SCOPE_FILTERS = ["department", "country", "level"]

export function toScope(filters: URLSearchParams) {
  const scope = new URLSearchParams()
  for (const name of SCOPE_FILTERS) {
    const value = filters.get(name)
    if (value) {
      scope.set(name, value)
    }
  }
  return scope.toString()
}

function useInsight<Result>(path: string, scope: string, isEnabled = true) {
  return useQuery({
    queryKey: ["insights", path, scope],
    queryFn: () => apiRequest<Result>(`insights/${path}?${scope}`),
    placeholderData: keepPreviousData,
    enabled: isEnabled,
  })
}

export const useOverview = (scope: string, isEnabled?: boolean) =>
  useInsight<Overview>("overview", scope, isEnabled)

export const useBreakdown = (dimension: BreakdownDimension, scope: string) =>
  useInsight<PayGroup[]>(`breakdown/${dimension}`, scope)

export const useGenderGap = (scope: string) =>
  useInsight<GenderGap>("gender-gap", scope)

export const useOutliers = (scope: string) =>
  useInsight<Outlier[]>("outliers", scope)
