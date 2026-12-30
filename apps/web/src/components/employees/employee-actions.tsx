"use client"

import {
  BanknoteIcon,
  MoreHorizontalIcon,
  PencilIcon,
  UserRoundCheckIcon,
  UserRoundXIcon,
} from "lucide-react"

import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { useSetActive } from "@/hooks/use-employees"
import type { Employee } from "@/lib/types"

type EmployeeActionsProps = {
  employee: Employee
  onEdit: () => void
  onChangeSalary: () => void
}

export function EmployeeActions({
  employee,
  onEdit,
  onChangeSalary,
}: EmployeeActionsProps) {
  const setActive = useSetActive()

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          aria-label={`Actions for ${employee.firstName} ${employee.lastName}`}
        >
          <MoreHorizontalIcon />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-44">
        <DropdownMenuItem
          disabled={!employee.isActive}
          onSelect={onChangeSalary}
        >
          <BanknoteIcon /> Change salary
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={onEdit}>
          <PencilIcon /> Edit details
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        {employee.isActive ? (
          <DropdownMenuItem
            variant="destructive"
            onSelect={() => setActive(employee, false)}
          >
            <UserRoundXIcon /> Deactivate
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem onSelect={() => setActive(employee, true)}>
            <UserRoundCheckIcon /> Reactivate
          </DropdownMenuItem>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
