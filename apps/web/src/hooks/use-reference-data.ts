"use client"

import { useQuery } from "@tanstack/react-query"

import { apiRequest } from "@/lib/api-client"
import type { ReferenceData } from "@/lib/types"

export function useReferenceData() {
  return useQuery({
    queryKey: ["reference"],
    queryFn: () => apiRequest<ReferenceData>("reference"),
    staleTime: Infinity,
  })
}
