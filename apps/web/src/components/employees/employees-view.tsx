"use client"

import { useCallback } from "react"
import { DownloadIcon, PlusIcon, UserCheckIcon } from "lucide-react"

import { useEmployeeDialogs } from "@/components/employees/employee-dialogs"
import { EmployeeTable } from "@/components/employees/employee-table"
import { ImportDialog } from "@/components/employees/import-dialog"
import { Pagination } from "@/components/employees/pagination"
import { SearchBox } from "@/components/employees/search-box"
import { FilterSelect } from "@/components/form/filter-select"
import { PageHeader } from "@/components/layout/page-header"
import { ScopeFilters } from "@/components/layout/scope-filters"
import { ErrorMessage, StateMessage } from "@/components/layout/state-message"
import { Button } from "@/components/ui/button"
import { Card } from "@/components/ui/card"
import { useEmployeeList } from "@/hooks/use-employees"
import { useUrlFilters } from "@/hooks/use-url-filters"

const STATUS_OPTIONS = [
  { value: "inactive", label: "Inactive" },
  { value: "all", label: "Active and inactive" },
]

const CLEARED_FILTERS = {
  search: null,
  department: null,
  country: null,
  level: null,
  status: null,
}

export function EmployeesView() {
  const { filters, setFilters } = useUrlFilters()
  const { data, error, refetch, isPlaceholderData, page, lastPage } =
    useEmployeeList(filters)
  const { add, edit, changeSalary, dialogs } = useEmployeeDialogs()

  const search = useCallback(
    (text: string) => setFilters({ search: text }),
    [setFilters]
  )
  const hasFilters = Object.keys(CLEARED_FILTERS).some((name) =>
    filters.has(name)
  )
  const clearButton = (
    <Button variant="ghost" onClick={() => setFilters(CLEARED_FILTERS)}>
      Clear filters
    </Button>
  )

  return (
    <div className="space-y-6">
      <PageHeader
        title="Employees"
        description="Everyone on payroll and what they earn today."
        actions={
          <>
            <Button variant="outline" asChild>
              <a href={`/api/hrms/employees/export?${filters}`} download>
                <DownloadIcon /> Export
              </a>
            </Button>
            <ImportDialog />
            <Button onClick={add}>
              <PlusIcon /> Add employee
            </Button>
          </>
        }
      />
      <div className="grid grid-cols-2 gap-2 sm:flex sm:flex-wrap sm:items-center">
        <div className="col-span-2">
          <SearchBox value={filters.get("search") ?? ""} onSearch={search} />
        </div>
        <ScopeFilters />
        <FilterSelect
          icon={UserCheckIcon}
          label="Status"
          anyLabel="Active"
          value={filters.get("status")}
          options={STATUS_OPTIONS}
          onChange={(status) => setFilters({ status })}
        />
        {hasFilters && clearButton}
      </div>
      <Card className="gap-0 overflow-hidden py-0">
        {error && !data ? (
          <ErrorMessage error={error} onRetry={refetch} />
        ) : data?.total === 0 ? (
          <StateMessage
            title="No employees found"
            description="Nobody matches these filters. Try a shorter search or fewer filters."
            action={hasFilters && clearButton}
          />
        ) : (
          <>
            <EmployeeTable
              employees={data?.items}
              isStale={isPlaceholderData}
              sort={{
                key: filters.get("sort") ?? "name",
                isDescending: filters.get("order") === "desc",
              }}
              onSort={({ key, isDescending }) =>
                setFilters({ sort: key, order: isDescending ? "desc" : null })
              }
              onEdit={edit}
              onChangeSalary={changeSalary}
            />
            {data && (
              <Pagination
                page={page}
                lastPage={lastPage}
                pageSize={data.pageSize}
                total={data.total}
                onPage={(nextPage) => setFilters({ page: String(nextPage) })}
              />
            )}
          </>
        )}
      </Card>
      {dialogs}
    </div>
  )
}
