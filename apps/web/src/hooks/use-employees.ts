"use client"

import { useEffect } from "react"
import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query"
import { toast } from "sonner"

import { apiRequest, sendJson } from "@/lib/api-client"
import {
  employeeKeys,
  patchEmployee,
  withNewRecord,
  withSalaryChange,
} from "@/lib/employee-cache"
import { sentenceCase } from "@/lib/form-errors"
import { formatMoney, todayIso } from "@/lib/format"
import type {
  Employee,
  EmployeePage,
  EmployeeProfile,
  SalaryChange,
  SalaryRecord,
} from "@/lib/types"

function listQuery(query: string) {
  return {
    queryKey: employeeKeys.list(query),
    queryFn: () => apiRequest<EmployeePage>(`employees?${query}`),
  }
}

function pageQuery(filters: URLSearchParams, page: number) {
  const params = new URLSearchParams(filters)
  params.set("page", String(page))
  params.sort()
  return params.toString()
}

export function useEmployeeList(filters: URLSearchParams) {
  const queryClient = useQueryClient()
  const page = Math.max(Number(filters.get("page")) || 1, 1)
  const result = useQuery({
    ...listQuery(pageQuery(filters, page)),
    placeholderData: keepPreviousData,
  })

  const lastPage = result.data
    ? Math.max(Math.ceil(result.data.total / result.data.pageSize), 1)
    : 1
  const nextQuery = pageQuery(filters, page + 1)
  const hasNextPage = !result.isPlaceholderData && page < lastPage

  useEffect(() => {
    if (hasNextPage) {
      void queryClient.prefetchQuery(listQuery(nextQuery))
    }
  }, [hasNextPage, nextQuery, queryClient])

  return { ...result, page, lastPage }
}

export function useEmployee(id: number) {
  return useQuery({
    queryKey: employeeKeys.detail(id),
    queryFn: () => apiRequest<Employee>(`employees/${id}`),
  })
}

export function useSalaryHistory(id: number) {
  return useQuery({
    queryKey: employeeKeys.salaries(id),
    queryFn: () => apiRequest<SalaryRecord[]>(`employees/${id}/salaries`),
  })
}

function useRefreshPayData() {
  const queryClient = useQueryClient()
  return () =>
    Promise.all([
      queryClient.invalidateQueries({ queryKey: employeeKeys.all }),
      queryClient.invalidateQueries({ queryKey: ["insights"] }),
    ])
}

export function useSaveEmployee(id?: number) {
  const refreshPayData = useRefreshPayData()
  return useMutation({
    mutationFn: (values: EmployeeProfile & { annualAmountMinor?: number }) =>
      id === undefined
        ? sendJson<Employee>("employees", "POST", values)
        : sendJson<Employee>(`employees/${id}`, "PUT", values),
    onSuccess: refreshPayData,
  })
}

export function useSetActive() {
  const queryClient = useQueryClient()
  const refreshPayData = useRefreshPayData()

  const mutation = useMutation({
    mutationFn: ({ employee, isActive }: { employee: Employee; isActive: boolean }) =>
      sendJson<Employee>(
        `employees/${employee.id}/${isActive ? "reactivate" : "deactivate"}`,
        "POST"
      ),
    onMutate: ({ employee, isActive }) =>
      patchEmployee(queryClient, employee.id, (current) => ({
        ...current,
        isActive,
        terminatedOn: isActive ? null : todayIso(),
      })),
    onError: (error, { employee }, rollback) => {
      rollback?.()
      toast.error(`Could not update ${employee.firstName}`, {
        id: `status-${employee.id}`,
        description: sentenceCase(error.message),
      })
    },
    onSettled: refreshPayData,
  })

  function setActive(employee: Employee, isActive: boolean) {
    mutation.mutate({ employee, isActive })
    toast.success(
      `${employee.firstName} ${employee.lastName} ${isActive ? "reactivated" : "deactivated"}`,
      {
        id: `status-${employee.id}`,
        action: {
          label: "Undo",
          onClick: () => mutation.mutate({ employee, isActive: !isActive }),
        },
      }
    )
  }

  return setActive
}

export function useChangeSalary() {
  const queryClient = useQueryClient()
  const refreshPayData = useRefreshPayData()

  const mutation = useMutation({
    mutationFn: ({ employee, change }: { employee: Employee; change: SalaryChange }) =>
      sendJson<Employee>(`employees/${employee.id}/salaries`, "POST", change),
    onMutate: async ({ employee, change }) => {
      const rollback = await patchEmployee(queryClient, employee.id, (current) =>
        withSalaryChange(current, change)
      )
      queryClient.setQueryData<SalaryRecord[]>(
        employeeKeys.salaries(employee.id),
        (history) => history && withNewRecord(history, employee, change)
      )
      return rollback
    },
    onError: (error, { employee }, rollback) => {
      rollback?.()
      toast.error(`Salary for ${employee.firstName} was not changed`, {
        id: `salary-${employee.id}`,
        description: sentenceCase(error.message),
      })
    },
    onSettled: refreshPayData,
  })

  function changeSalary(employee: Employee, change: SalaryChange) {
    const isScheduled = change.effectiveFrom > todayIso()
    const isUndoable =
      !isScheduled &&
      employee.annualAmountMinor !== null &&
      change.effectiveFrom >= (employee.salarySince ?? "")

    mutation.mutate({ employee, change })
    toast.success(
      `${employee.firstName}'s salary ${isScheduled ? "change scheduled" : "updated"}`,
      {
        id: `salary-${employee.id}`,
        description: formatMoney(
          change.annualAmountMinor,
          employee.currencyCode,
          employee.minorUnitDigits
        ),
        action: isUndoable
          ? {
              label: "Undo",
              onClick: () =>
                mutation.mutate({
                  employee,
                  change: {
                    annualAmountMinor: employee.annualAmountMinor!,
                    effectiveFrom: change.effectiveFrom,
                    reason: "correction",
                    note: "Undid the previous change",
                  },
                }),
            }
          : undefined,
      }
    )
  }

  return changeSalary
}
