import type { FieldValues, Path, UseFormSetError } from "react-hook-form"

import { ApiError } from "@/lib/api-client"

export function sentenceCase(message: string) {
  return message.charAt(0).toUpperCase() + message.slice(1)
}

export function applyServerErrors<Values extends FieldValues>(
  error: Error,
  setError: UseFormSetError<Values>
) {
  const fieldErrors = error instanceof ApiError ? Object.entries(error.fields) : []
  for (const [field, message] of fieldErrors) {
    setError(field as Path<Values>, { message: sentenceCase(message) })
  }
  if (fieldErrors.length === 0) {
    setError("root", { message: sentenceCase(error.message) })
  }
}
