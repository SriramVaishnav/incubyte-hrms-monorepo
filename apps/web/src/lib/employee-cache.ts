import type { QueryClient, QueryKey } from "@tanstack/react-query"

import { todayIso } from "@/lib/format"
import type {
  Employee,
  EmployeePage,
  SalaryChange,
  SalaryRecord,
} from "@/lib/types"

export const employeeKeys = {
  all: ["employees"] as const,
  lists: ["employees", "list"] as const,
  list: (query: string) => ["employees", "list", query] as const,
  detail: (id: number) => ["employees", "detail", id] as const,
  salaries: (id: number) => ["employees", "salaries", id] as const,
}

export const OPTIMISTIC_RECORD_ID = -1

export function withSalaryChange(
  employee: Employee,
  change: SalaryChange,
  today = todayIso()
): Employee {
  const startsLater = change.effectiveFrom > today
  const isSuperseded =
    employee.salarySince !== null && change.effectiveFrom < employee.salarySince
  if (startsLater || isSuperseded) {
    return employee
  }
  const { annualAmountMinor, annualAmountUsd } = employee
  return {
    ...employee,
    annualAmountMinor: change.annualAmountMinor,
    annualAmountUsd:
      annualAmountMinor && annualAmountUsd
        ? (annualAmountUsd / annualAmountMinor) * change.annualAmountMinor
        : annualAmountUsd,
    salarySince: change.effectiveFrom,
  }
}

export function withNewRecord(
  history: SalaryRecord[],
  employee: Employee,
  change: SalaryChange,
  today = todayIso()
): SalaryRecord[] {
  const position = history.findIndex(
    (record) => record.effectiveFrom <= change.effectiveFrom
  )
  const insertAt = position === -1 ? history.length : position
  const previous = history[insertAt]
  const added: SalaryRecord = {
    ...change,
    id: OPTIMISTIC_RECORD_ID,
    currencyCode: employee.currencyCode,
    minorUnitDigits: employee.minorUnitDigits,
    changePercent: previous
      ? (change.annualAmountMinor / previous.annualAmountMinor - 1) * 100
      : null,
    isCurrent: false,
    changedBy: null,
  }
  const records = history.toSpliced(insertAt, 0, added)
  const currentIndex = records.findIndex(
    (record) => record.effectiveFrom <= today
  )
  return records.map((record, index) => ({
    ...record,
    isCurrent: index === currentIndex,
  }))
}

export async function patchEmployee(
  queryClient: QueryClient,
  id: number,
  patch: (employee: Employee) => Employee
) {
  await queryClient.cancelQueries({ queryKey: employeeKeys.all })
  const snapshots: [QueryKey, unknown][] = queryClient.getQueriesData({
    queryKey: employeeKeys.all,
  })

  queryClient.setQueriesData<EmployeePage>(
    { queryKey: employeeKeys.lists },
    (page) =>
      page && {
        ...page,
        items: page.items.map((item) => (item.id === id ? patch(item) : item)),
      }
  )
  queryClient.setQueryData<Employee>(
    employeeKeys.detail(id),
    (employee) => employee && patch(employee)
  )

  return () => {
    for (const [queryKey, data] of snapshots) {
      queryClient.setQueryData(queryKey, data)
    }
  }
}
