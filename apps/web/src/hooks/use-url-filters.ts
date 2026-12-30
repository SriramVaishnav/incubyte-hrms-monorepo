"use client"

import { useCallback } from "react"
import { usePathname, useRouter, useSearchParams } from "next/navigation"

export function useUrlFilters() {
  const router = useRouter()
  const pathname = usePathname()
  const searchParams = useSearchParams()

  const setFilters = useCallback(
    (changes: Record<string, string | null>) => {
      const next = new URLSearchParams(searchParams)
      if (!("page" in changes)) {
        next.delete("page")
      }
      for (const [name, value] of Object.entries(changes)) {
        if (value) {
          next.set(name, value)
        } else {
          next.delete(name)
        }
      }
      const query = next.toString()
      router.replace(query ? `${pathname}?${query}` : pathname, {
        scroll: false,
      })
    },
    [pathname, router, searchParams]
  )

  return { filters: searchParams, setFilters }
}
