"use client"

import { ArrowDownIcon, ArrowUpIcon, ChevronsUpDownIcon } from "lucide-react"
import Link from "next/link"

import { EmployeeActions } from "@/components/employees/employee-actions"
import { SalaryAmount } from "@/components/employees/salary-amount"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { formatDate } from "@/lib/format"
import type { Employee } from "@/lib/types"
import { cn } from "@/lib/utils"

const SKELETON_ROWS = 10

type Column = { sortKey: string; label: string; className?: string }

const COLUMNS: Column[] = [
  { sortKey: "name", label: "Employee" },
  {
    sortKey: "department",
    label: "Role",
    className: "hidden md:table-cell",
  },
  { sortKey: "level", label: "Level", className: "hidden lg:table-cell" },
  { sortKey: "country", label: "Country", className: "hidden lg:table-cell" },
  { sortKey: "hiredOn", label: "Hired", className: "hidden xl:table-cell" },
  { sortKey: "salary", label: "Annual salary", className: "text-right" },
]

type Sort = { key: string; isDescending: boolean }

function SortIcon({ column, sort }: { column: Column; sort: Sort }) {
  if (column.sortKey !== sort.key) {
    return <ChevronsUpDownIcon className="size-3.5 opacity-40" />
  }
  const DirectionIcon = sort.isDescending ? ArrowDownIcon : ArrowUpIcon
  return <DirectionIcon className="size-3.5" />
}

function ariaSort(column: Column, sort: Sort) {
  if (column.sortKey !== sort.key) {
    return "none"
  }
  return sort.isDescending ? "descending" : "ascending"
}

function SkeletonRows() {
  return Array.from({ length: SKELETON_ROWS }, (_, row) => (
    <TableRow key={row}>
      {COLUMNS.map((column) => (
        <TableCell key={column.sortKey} className={column.className}>
          <Skeleton className="my-1.5 h-6 w-full max-w-40" />
        </TableCell>
      ))}
      <TableCell />
    </TableRow>
  ))
}

type EmployeeTableProps = {
  employees: Employee[] | undefined
  isStale: boolean
  sort: Sort
  onSort: (sort: Sort) => void
  onEdit: (employee: Employee) => void
  onChangeSalary: (employee: Employee) => void
}

export function EmployeeTable({
  employees,
  isStale,
  sort,
  onSort,
  onEdit,
  onChangeSalary,
}: EmployeeTableProps) {
  return (
    <Table className={cn("transition-opacity", isStale && "opacity-60")}>
      <TableHeader>
        <TableRow className="hover:bg-transparent">
          {COLUMNS.map((column) => (
            <TableHead
              key={column.sortKey}
              className={column.className}
              aria-sort={ariaSort(column, sort)}
            >
              <button
                type="button"
                className="inline-flex items-center gap-1 rounded-sm text-xs font-medium text-muted-foreground outline-none hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring"
                onClick={() =>
                  onSort({
                    key: column.sortKey,
                    isDescending:
                      column.sortKey === sort.key && !sort.isDescending,
                  })
                }
              >
                {column.label}
                <SortIcon column={column} sort={sort} />
              </button>
            </TableHead>
          ))}
          <TableHead className="w-12">
            <span className="sr-only">Actions</span>
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {!employees && <SkeletonRows />}
        {employees?.map((employee) => (
          <TableRow key={employee.id}>
            <TableCell className="max-w-48 sm:max-w-72">
              <div className="flex items-center gap-2">
                <Link
                  href={`/employees/${employee.id}`}
                  className="truncate font-medium hover:underline"
                >
                  {employee.firstName} {employee.lastName}
                </Link>
                {!employee.isActive && <Badge variant="outline">Inactive</Badge>}
              </div>
              <p className="truncate text-xs text-muted-foreground">
                {employee.email}
              </p>
            </TableCell>
            <TableCell className={COLUMNS[1].className}>
              <p>{employee.jobTitle}</p>
              <p className="text-xs text-muted-foreground">
                {employee.departmentName}
              </p>
            </TableCell>
            <TableCell className={COLUMNS[2].className}>
              {employee.jobLevelName}
            </TableCell>
            <TableCell className={COLUMNS[3].className}>
              {employee.countryName}
            </TableCell>
            <TableCell
              className={cn(COLUMNS[4].className, "text-muted-foreground")}
            >
              {formatDate(employee.hiredOn)}
            </TableCell>
            <TableCell className={COLUMNS[5].className}>
              <SalaryAmount employee={employee} />
            </TableCell>
            <TableCell>
              <EmployeeActions
                employee={employee}
                onEdit={() => onEdit(employee)}
                onChangeSalary={() => onChangeSalary(employee)}
              />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  )
}
