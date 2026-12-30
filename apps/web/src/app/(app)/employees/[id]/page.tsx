import type { Metadata } from "next"
import { notFound } from "next/navigation"

import { EmployeeDetail } from "@/components/employees/employee-detail"

export const metadata: Metadata = { title: "Employee" }

export default async function EmployeePage({
  params,
}: PageProps<"/employees/[id]">) {
  const id = Number((await params).id)
  if (!Number.isInteger(id) || id < 1) {
    notFound()
  }
  return <EmployeeDetail id={id} />
}
