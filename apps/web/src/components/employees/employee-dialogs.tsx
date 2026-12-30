"use client"

import { useState } from "react"

import { EmployeeSheet } from "@/components/employees/employee-sheet"
import { SalaryDialog } from "@/components/employees/salary-dialog"
import type { Employee } from "@/lib/types"

type OpenDialog =
  | { kind: "add" }
  | { kind: "edit"; employee: Employee }
  | { kind: "salary"; employee: Employee }

export function useEmployeeDialogs() {
  const [openDialog, setOpenDialog] = useState<OpenDialog | null>(null)
  const close = () => setOpenDialog(null)

  return {
    add: () => setOpenDialog({ kind: "add" }),
    edit: (employee: Employee) => setOpenDialog({ kind: "edit", employee }),
    changeSalary: (employee: Employee) =>
      setOpenDialog({ kind: "salary", employee }),
    dialogs: (
      <>
        <EmployeeSheet
          isOpen={openDialog?.kind === "add" || openDialog?.kind === "edit"}
          employee={
            openDialog?.kind === "edit" ? openDialog.employee : undefined
          }
          onClose={close}
        />
        <SalaryDialog
          employee={openDialog?.kind === "salary" ? openDialog.employee : null}
          onClose={close}
        />
      </>
    ),
  }
}
