import { QueryClient } from "@tanstack/react-query"
import { describe, expect, it } from "vitest"

import {
  employeeKeys,
  patchEmployee,
  withNewRecord,
  withSalaryChange,
} from "@/lib/employee-cache"
import type { Employee, SalaryChange, SalaryRecord } from "@/lib/types"

const TODAY = "2026-06-01"

const employee: Employee = {
  id: 7,
  employeeCode: "ACME-00007",
  firstName: "Asha",
  lastName: "Rao",
  email: "asha@acme.example",
  gender: "female",
  jobTitle: "Engineer",
  departmentId: 1,
  departmentName: "Engineering",
  jobLevelId: 2,
  jobLevelCode: "L2",
  jobLevelName: "Intermediate",
  countryCode: "IN",
  countryName: "India",
  hiredOn: "2024-01-01",
  terminatedOn: null,
  isActive: true,
  annualAmountMinor: 100_000,
  annualAmountUsd: 12,
  salarySince: "2026-04-01",
  currencyCode: "INR",
  minorUnitDigits: 2,
}

const raise: SalaryChange = {
  annualAmountMinor: 150_000,
  effectiveFrom: "2026-05-01",
  reason: "promotion",
  note: "",
}

const hireRecord: SalaryRecord = {
  id: 1,
  annualAmountMinor: 100_000,
  currencyCode: "INR",
  minorUnitDigits: 2,
  effectiveFrom: "2026-04-01",
  reason: "hire",
  note: "",
  changePercent: null,
  isCurrent: true,
  changedBy: null,
}

describe("withSalaryChange", () => {
  it("applies the new salary and scales the USD value", () => {
    expect(withSalaryChange(employee, raise, TODAY)).toMatchObject({
      annualAmountMinor: 150_000,
      annualAmountUsd: 18,
      salarySince: "2026-05-01",
    })
  })

  it("keeps current pay when the change is scheduled", () => {
    const scheduled = { ...raise, effectiveFrom: "2026-07-01" }
    expect(withSalaryChange(employee, scheduled, TODAY)).toBe(employee)
  })

  it("keeps current pay when a newer record exists", () => {
    const backdated = { ...raise, effectiveFrom: "2025-01-01" }
    expect(withSalaryChange(employee, backdated, TODAY)).toBe(employee)
  })
})

describe("withNewRecord", () => {
  it("makes a past change the current record", () => {
    const [added, previous] = withNewRecord([hireRecord], employee, raise, TODAY)
    expect(added).toMatchObject({ isCurrent: true, changePercent: 50 })
    expect(previous.isCurrent).toBe(false)
  })

  it("lists a scheduled change without making it current", () => {
    const scheduled = { ...raise, effectiveFrom: "2026-07-01" }
    const records = withNewRecord([hireRecord], employee, scheduled, TODAY)
    expect(records.map(({ isCurrent }) => isCurrent)).toEqual([false, true])
  })

  it("puts a backdated change in date order", () => {
    const backdated = { ...raise, effectiveFrom: "2025-01-01" }
    const records = withNewRecord([hireRecord], employee, backdated, TODAY)
    expect(records.map(({ effectiveFrom }) => effectiveFrom)).toEqual([
      "2026-04-01",
      "2025-01-01",
    ])
  })
})

describe("patchEmployee", () => {
  it("updates lists and detail, then rolls both back", async () => {
    const queryClient = new QueryClient()
    const page = { items: [employee], total: 1, page: 1, pageSize: 25 }
    queryClient.setQueryData(employeeKeys.list("page=1"), page)
    queryClient.setQueryData(employeeKeys.detail(7), employee)

    const rollback = await patchEmployee(queryClient, 7, (current) => ({
      ...current,
      isActive: false,
    }))
    expect(queryClient.getQueryData(employeeKeys.list("page=1"))).toMatchObject({
      items: [{ isActive: false }],
    })
    expect(queryClient.getQueryData(employeeKeys.detail(7))).toMatchObject({
      isActive: false,
    })

    rollback()
    expect(queryClient.getQueryData(employeeKeys.list("page=1"))).toEqual(page)
    expect(queryClient.getQueryData(employeeKeys.detail(7))).toEqual(employee)
  })
})
