"use client"

import type { ReactNode } from "react"
import { ArrowLeftIcon, BanknoteIcon } from "lucide-react"
import Link from "next/link"

import { EmployeeActions } from "@/components/employees/employee-actions"
import { useEmployeeDialogs } from "@/components/employees/employee-dialogs"
import { SalaryChart } from "@/components/employees/salary-chart"
import { SalaryTimeline } from "@/components/employees/salary-timeline"
import { PageHeader } from "@/components/layout/page-header"
import { Stat } from "@/components/layout/stat"
import { ErrorMessage } from "@/components/layout/state-message"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import { useEmployee, useSalaryHistory } from "@/hooks/use-employees"
import { useOverview } from "@/hooks/use-insights"
import {
  formatCount,
  formatDate,
  formatMoney,
  formatSignedPercent,
  formatUsd,
  genderLabels,
  todayIso,
} from "@/lib/format"
import type { Employee, Overview } from "@/lib/types"

function toPeerScope(employee: Employee | undefined) {
  return employee
    ? new URLSearchParams({
        department: String(employee.departmentId),
        country: employee.countryCode,
        level: String(employee.jobLevelId),
      }).toString()
    : ""
}

function describePeers(employee: Employee, peers: Overview | undefined) {
  if (!peers || peers.headcount < 2 || employee.annualAmountUsd === null) {
    return "Not enough peers to compare"
  }
  const difference = (employee.annualAmountUsd / peers.medianUsd - 1) * 100
  return `${formatSignedPercent(difference)} vs the ${formatCount(peers.headcount)} people in this group`
}

function Detail({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex justify-between gap-4 py-2.5 text-sm">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="text-right wrap-anywhere">{children}</dd>
    </div>
  )
}

function DetailSkeleton() {
  return (
    <div className="space-y-6" aria-label="Loading employee">
      <Skeleton className="h-8 w-56" />
      <div className="grid gap-4 md:grid-cols-3">
        {["salary", "usd", "peers"].map((name) => (
          <Skeleton key={name} className="h-28" />
        ))}
      </div>
      <Skeleton className="h-80" />
    </div>
  )
}

export function EmployeeDetail({ id }: { id: number }) {
  const { data: employee, error, refetch } = useEmployee(id)
  const { data: history } = useSalaryHistory(id)
  const { data: peers } = useOverview(
    toPeerScope(employee),
    employee !== undefined
  )
  const { edit, changeSalary, dialogs } = useEmployeeDialogs()

  if (error && !employee) {
    return <ErrorMessage error={error} onRetry={refetch} />
  }
  if (!employee) {
    return <DetailSkeleton />
  }

  return (
    <div className="space-y-6">
      <Link
        href="/employees"
        className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeftIcon className="size-4" /> All employees
      </Link>
      <PageHeader
        title={
          <span className="flex flex-wrap items-center gap-3">
            {employee.firstName} {employee.lastName}
            {!employee.isActive && <Badge variant="outline">Inactive</Badge>}
          </span>
        }
        description={`${employee.jobTitle} · ${employee.countryName}`}
        actions={
          <>
            <Button
              disabled={!employee.isActive}
              onClick={() => changeSalary(employee)}
            >
              <BanknoteIcon /> Change salary
            </Button>
            <EmployeeActions
              employee={employee}
              onEdit={() => edit(employee)}
              onChangeSalary={() => changeSalary(employee)}
            />
          </>
        }
      />
      <div className="grid gap-4 md:grid-cols-3">
        <Stat
          label="Current salary"
          value={
            employee.annualAmountMinor === null
              ? "Not set"
              : formatMoney(
                  employee.annualAmountMinor,
                  employee.currencyCode,
                  employee.minorUnitDigits
                )
          }
          detail={
            employee.salarySince && `Since ${formatDate(employee.salarySince)}`
          }
        />
        <Stat
          label="In US dollars"
          value={
            employee.annualAmountUsd === null
              ? "Not set"
              : formatUsd(employee.annualAmountUsd)
          }
          detail={peers && `Rates from ${formatDate(peers.ratesAsOf)}`}
        />
        <Stat
          label="Same role, level and country"
          value={peers && formatUsd(peers.medianUsd)}
          detail={peers && describePeers(employee, peers)}
        />
      </div>
      <div className="grid items-start gap-6 lg:grid-cols-[2fr_1fr]">
        <Card className="pb-0">
          <CardHeader>
            <CardTitle>Salary history</CardTitle>
          </CardHeader>
          {history ? (
            <>
              <CardContent>
                <SalaryChart
                  history={history}
                  lastDay={employee.terminatedOn ?? todayIso()}
                />
              </CardContent>
              <div className="border-t">
                <SalaryTimeline history={history} />
              </div>
            </>
          ) : (
            <CardContent className="pb-6">
              <Skeleton className="h-56" />
            </CardContent>
          )}
        </Card>
        <Card>
          <CardHeader>
            <CardTitle>Details</CardTitle>
          </CardHeader>
          <CardContent>
            <dl className="divide-y">
              <Detail label="Employee ID">{employee.employeeCode}</Detail>
              <Detail label="Email">{employee.email}</Detail>
              <Detail label="Department">{employee.departmentName}</Detail>
              <Detail label="Level">
                {employee.jobLevelName} ({employee.jobLevelCode})
              </Detail>
              <Detail label="Gender">{genderLabels[employee.gender]}</Detail>
              <Detail label="Hired">{formatDate(employee.hiredOn)}</Detail>
              {employee.terminatedOn && (
                <Detail label="Last working day">
                  {formatDate(employee.terminatedOn)}
                </Detail>
              )}
            </dl>
          </CardContent>
        </Card>
      </div>
      {dialogs}
    </div>
  )
}
