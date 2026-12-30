import type { ComponentProps, ReactNode } from "react"

import { Field, FieldError, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"

type TextFieldProps = ComponentProps<typeof Input> & {
  name: string
  label: string
  error?: string
  hint?: ReactNode
}

export function TextField({
  name,
  label,
  error,
  hint,
  ...inputProps
}: TextFieldProps) {
  const errorId = `${name}-error`

  return (
    <Field data-invalid={Boolean(error)}>
      <FieldLabel htmlFor={name}>{label}</FieldLabel>
      <Input
        id={name}
        name={name}
        aria-invalid={Boolean(error)}
        aria-describedby={error ? errorId : undefined}
        {...inputProps}
      />
      {hint && !error && (
        <p className="text-xs text-muted-foreground">{hint}</p>
      )}
      {error && <FieldError id={errorId}>{error}</FieldError>}
    </Field>
  )
}
