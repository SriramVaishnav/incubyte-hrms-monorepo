"use client"

import { zodResolver } from "@hookform/resolvers/zod"
import { Controller, useForm, useWatch } from "react-hook-form"
import { toast } from "sonner"
import { z } from "zod"

import { SelectField, type SelectOption } from "@/components/form/select-field"
import { SubmitButton } from "@/components/form/submit-button"
import { TextField } from "@/components/form/text-field"
import { FieldError, FieldGroup } from "@/components/ui/field"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet"
import { useSaveEmployee } from "@/hooks/use-employees"
import { useReferenceData } from "@/hooks/use-reference-data"
import { applyServerErrors } from "@/lib/form-errors"
import { genderLabels, parseMoney, todayIso } from "@/lib/format"
import { toOptions } from "@/lib/reference-options"
import type { Employee, Gender, ReferenceData } from "@/lib/types"

const requiredText = z.string().trim().min(1, "Required").max(120, "Too long")
const requiredChoice = z.string().min(1, "Choose one")

const profileSchema = z.object({
  firstName: requiredText,
  lastName: requiredText,
  email: z.email("Enter a valid email"),
  gender: requiredChoice,
  jobTitle: requiredText,
  departmentId: requiredChoice,
  jobLevelId: requiredChoice,
  countryCode: requiredChoice,
  hiredOn: z.string().min(1, "Choose a date"),
  annualAmountMinor: z.string(),
})

type EmployeeValues = z.infer<typeof profileSchema>

const GENDER_OPTIONS: SelectOption[] = Object.entries(genderLabels).map(
  ([value, label]) => ({ value, label })
)

function initialValues(employee?: Employee): EmployeeValues {
  return {
    firstName: employee?.firstName ?? "",
    lastName: employee?.lastName ?? "",
    email: employee?.email ?? "",
    gender: employee?.gender ?? "",
    jobTitle: employee?.jobTitle ?? "",
    departmentId: employee ? String(employee.departmentId) : "",
    jobLevelId: employee ? String(employee.jobLevelId) : "",
    countryCode: employee?.countryCode ?? "",
    hiredOn: employee?.hiredOn ?? todayIso(),
    annualAmountMinor: "",
  }
}

type EmployeeFormProps = {
  employee?: Employee
  reference: ReferenceData | undefined
  onSaved: () => void
}

function EmployeeForm({ employee, reference, onSaved }: EmployeeFormProps) {
  const form = useForm<EmployeeValues>({
    resolver: zodResolver(profileSchema),
    defaultValues: initialValues(employee),
  })
  const { errors } = form.formState
  const save = useSaveEmployee(employee?.id)
  const options = toOptions(reference)
  const countryCode = useWatch({ control: form.control, name: "countryCode" })
  const country = reference?.countries.find(({ code }) => code === countryCode)

  function submit(values: EmployeeValues) {
    const annualAmountMinor = parseMoney(
      values.annualAmountMinor,
      country?.minorUnitDigits ?? 2
    )
    if (!employee && annualAmountMinor === null) {
      form.setError("annualAmountMinor", {
        message: "Enter an amount above zero",
      })
      return
    }
    save.mutate(
      {
        ...values,
        gender: values.gender as Gender,
        departmentId: Number(values.departmentId),
        jobLevelId: Number(values.jobLevelId),
        annualAmountMinor: employee ? undefined : annualAmountMinor!,
      },
      {
        onSuccess: (saved) => {
          toast.success(
            `${saved.firstName} ${saved.lastName} ${employee ? "updated" : "added"}`
          )
          onSaved()
        },
        onError: (error) => applyServerErrors(error, form.setError),
      }
    )
  }

  function renderSelect(
    name: "gender" | "departmentId" | "jobLevelId" | "countryCode",
    label: string,
    choices: SelectOption[]
  ) {
    return (
      <Controller
        control={form.control}
        name={name}
        render={({ field }) => (
          <SelectField
            name={name}
            label={label}
            value={field.value}
            options={choices}
            onChange={field.onChange}
            error={errors[name]?.message}
          />
        )}
      />
    )
  }

  return (
    <form
      noValidate
      onSubmit={form.handleSubmit(submit)}
      className="flex min-h-0 flex-1 flex-col"
    >
      <FieldGroup className="flex-1 overflow-y-auto px-4 pb-6">
        <div className="grid gap-5 sm:grid-cols-2">
          <TextField
            label="First name"
            error={errors.firstName?.message}
            {...form.register("firstName")}
          />
          <TextField
            label="Last name"
            error={errors.lastName?.message}
            {...form.register("lastName")}
          />
        </div>
        <TextField
          label="Work email"
          type="email"
          error={errors.email?.message}
          {...form.register("email")}
        />
        {renderSelect("gender", "Gender", GENDER_OPTIONS)}
        <TextField
          label="Job title"
          error={errors.jobTitle?.message}
          {...form.register("jobTitle")}
        />
        <div className="grid gap-5 sm:grid-cols-2">
          {renderSelect("departmentId", "Department", options.departments)}
          {renderSelect("jobLevelId", "Level", options.jobLevels)}
          {renderSelect("countryCode", "Country", options.countries)}
          <TextField
            label="Hire date"
            type="date"
            error={errors.hiredOn?.message}
            {...form.register("hiredOn")}
          />
        </div>
        {!employee && (
          <TextField
            label={
              country
                ? `Annual salary (${country.currencyCode})`
                : "Annual salary"
            }
            inputMode="decimal"
            autoComplete="off"
            hint="Gross base pay, in the currency of the chosen country"
            error={errors.annualAmountMinor?.message}
            {...form.register("annualAmountMinor")}
          />
        )}
        {errors.root && <FieldError>{errors.root.message}</FieldError>}
      </FieldGroup>
      <div className="border-t p-4">
        <SubmitButton className="w-full" isPending={save.isPending}>
          {employee ? "Save changes" : "Add employee"}
        </SubmitButton>
      </div>
    </form>
  )
}

type EmployeeSheetProps = {
  isOpen: boolean
  employee?: Employee
  onClose: () => void
}

export function EmployeeSheet({
  isOpen,
  employee,
  onClose,
}: EmployeeSheetProps) {
  const { data: reference } = useReferenceData()

  return (
    <Sheet open={isOpen} onOpenChange={(open) => !open && onClose()}>
      <SheetContent className="w-full gap-0 sm:max-w-md">
        <SheetHeader>
          <SheetTitle>{employee ? "Edit employee" : "Add employee"}</SheetTitle>
          <SheetDescription>
            {employee
              ? "Pay is changed separately, so it always has a date and reason."
              : "Their starting salary becomes the first record in their pay history."}
          </SheetDescription>
        </SheetHeader>
        <EmployeeForm
          employee={employee}
          reference={reference}
          onSaved={onClose}
        />
      </SheetContent>
    </Sheet>
  )
}
