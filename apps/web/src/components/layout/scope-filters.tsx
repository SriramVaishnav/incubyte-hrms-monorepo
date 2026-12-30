"use client"

import { FilterSelect } from "@/components/form/filter-select"
import { useReferenceData } from "@/hooks/use-reference-data"
import { useUrlFilters } from "@/hooks/use-url-filters"
import { toOptions } from "@/lib/reference-options"

export function ScopeFilters() {
  const { filters, setFilters } = useUrlFilters()
  const { data } = useReferenceData()
  const options = toOptions(data)

  return (
    <>
      <FilterSelect
        label="Department"
        anyLabel="All departments"
        value={filters.get("department")}
        options={options.departments}
        onChange={(department) => setFilters({ department })}
      />
      <FilterSelect
        label="Country"
        anyLabel="All countries"
        value={filters.get("country")}
        options={options.countries}
        onChange={(country) => setFilters({ country })}
      />
      <FilterSelect
        label="Level"
        anyLabel="All levels"
        value={filters.get("level")}
        options={options.jobLevels}
        onChange={(level) => setFilters({ level })}
      />
    </>
  )
}
