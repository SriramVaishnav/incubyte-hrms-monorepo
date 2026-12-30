"use client"

import { useState } from "react"

import { SelectField } from "@/components/form/select-field"
import { TextField } from "@/components/form/text-field"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { FieldGroup } from "@/components/ui/field"
import { useChangeSalary } from "@/hooks/use-employees"
import {
  formatMoney,
  formatSignedPercent,
  parseMoney,
  reasonLabels,
  toMoneyInput,
  todayIso,
} from "@/lib/format"
import type { Employee, SalaryReason } from "@/lib/types"

const LARGE_CHANGE_PERCENT = 25

const REASON_OPTIONS = Object.entries(reasonLabels)
  .filter(([value]) => value !== "hire")
  .map(([value, label]) => ({ value, label }))

type SalaryFormProps = { employee: Employee; onClose: () => void }

function SalaryForm({ employee, onClose }: SalaryFormProps) {
  const { annualAmountMinor, currencyCode, minorUnitDigits } = employee
  const [amount, setAmount] = useState(
    annualAmountMinor === null
      ? ""
      : toMoneyInput(annualAmountMinor, minorUnitDigits)
  )
  const [effectiveFrom, setEffectiveFrom] = useState(todayIso)
  const [reason, setReason] = useState<SalaryReason>("annual_review")
  const [note, setNote] = useState("")
  const [showErrors, setShowErrors] = useState(false)
  const changeSalary = useChangeSalary()

  const amountMinor = parseMoney(amount, minorUnitDigits)
  const changePercent =
    amountMinor !== null && annualAmountMinor !== null
      ? (amountMinor / annualAmountMinor - 1) * 100
      : null

  function findAmountError() {
    if (amountMinor === null) {
      return minorUnitDigits === 0
        ? "Enter a whole amount above zero"
        : "Enter an amount above zero"
    }
    return amountMinor === annualAmountMinor
      ? "This is already the current salary"
      : undefined
  }

  const amountError = findAmountError()
  const dateError =
    effectiveFrom < employee.hiredOn
      ? "Must be on or after the hire date"
      : undefined

  function submit(event: React.FormEvent) {
    event.preventDefault()
    if (amountError || dateError || amountMinor === null) {
      setShowErrors(true)
      return
    }
    changeSalary(employee, {
      annualAmountMinor: amountMinor,
      effectiveFrom,
      reason,
      note,
    })
    onClose()
  }

  return (
    <form onSubmit={submit} noValidate>
      <FieldGroup>
        <TextField
          name="amount"
          label={`Annual salary (${currencyCode})`}
          inputMode="decimal"
          autoComplete="off"
          autoFocus
          onFocus={(event) => event.target.select()}
          value={amount}
          onChange={(event) => setAmount(event.target.value)}
          error={showErrors ? amountError : undefined}
          hint={
            changePercent ? (
              <span className="tabular-nums">
                {formatMoney(amountMinor!, currencyCode, minorUnitDigits)},{" "}
                {formatSignedPercent(changePercent)}
                {Math.abs(changePercent) >= LARGE_CHANGE_PERCENT &&
                  ". That is a large change, please double-check."}
              </span>
            ) : (
              "Gross base pay for a full year"
            )
          }
        />
        <TextField
          name="effectiveFrom"
          label="Effective from"
          type="date"
          min={employee.hiredOn}
          value={effectiveFrom}
          onChange={(event) => setEffectiveFrom(event.target.value)}
          error={
            effectiveFrom === "" && showErrors ? "Choose a date" : dateError
          }
        />
        <SelectField
          name="reason"
          label="Reason"
          value={reason}
          options={REASON_OPTIONS}
          onChange={(value) => setReason(value as SalaryReason)}
        />
        <TextField
          name="note"
          label="Note (optional)"
          maxLength={500}
          autoComplete="off"
          value={note}
          onChange={(event) => setNote(event.target.value)}
        />
      </FieldGroup>
      <DialogFooter className="mt-6">
        <Button type="button" variant="outline" onClick={onClose}>
          Cancel
        </Button>
        <Button type="submit">
          {effectiveFrom > todayIso() ? "Schedule change" : "Save salary"}
        </Button>
      </DialogFooter>
    </form>
  )
}

type SalaryDialogProps = { employee: Employee | null; onClose: () => void }

export function SalaryDialog({ employee, onClose }: SalaryDialogProps) {
  return (
    <Dialog open={employee !== null} onOpenChange={(isOpen) => !isOpen && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Change salary</DialogTitle>
          <DialogDescription>
            {employee &&
              `${employee.firstName} ${employee.lastName}, ${employee.jobTitle}. Past pay stays in the history.`}
          </DialogDescription>
        </DialogHeader>
        {employee && <SalaryForm employee={employee} onClose={onClose} />}
      </DialogContent>
    </Dialog>
  )
}
