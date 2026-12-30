"use client"

import { useState } from "react"
import Link from "next/link"

import { AuthCard } from "@/components/auth/auth-card"
import { DemoButton } from "@/components/auth/demo-button"
import { useSignIn, type Credentials } from "@/components/auth/use-sign-in"
import { VerifyCodeForm } from "@/components/auth/verify-code-form"
import { SubmitButton } from "@/components/form/submit-button"
import { TextField } from "@/components/form/text-field"
import { FieldError, FieldGroup, FieldSeparator } from "@/components/ui/field"
import { EMAIL_NOT_VERIFIED } from "@/lib/auth-errors"

export function LoginForm() {
  const [credentials, setCredentials] = useState<Credentials>({
    email: "",
    password: "",
  })
  const [error, setError] = useState<string | null>(null)
  const [needsCode, setNeedsCode] = useState(false)
  const { startSession, isPending } = useSignIn()

  if (needsCode) {
    return (
      <VerifyCodeForm
        credentials={credentials}
        onBack={() => setNeedsCode(false)}
      />
    )
  }

  async function submit(event: React.FormEvent) {
    event.preventDefault()
    setError(null)
    const failure = await startSession("password", credentials)
    if (failure === EMAIL_NOT_VERIFIED) {
      setNeedsCode(true)
    } else {
      setError(failure)
    }
  }

  function updateField(event: React.ChangeEvent<HTMLInputElement>) {
    setCredentials({ ...credentials, [event.target.name]: event.target.value })
  }

  return (
    <AuthCard
      title="Welcome back"
      description="Sign in to manage salaries and pay insights."
      footer={
        <>
          New here?{" "}
          <Link
            href="/signup"
            className="font-medium text-foreground hover:underline"
          >
            Create an account
          </Link>
        </>
      }
    >
      <form onSubmit={submit}>
        <FieldGroup>
          <DemoButton />
          <FieldSeparator>or</FieldSeparator>
          <TextField
            name="email"
            label="Email"
            type="email"
            autoComplete="email"
            required
            value={credentials.email}
            onChange={updateField}
          />
          <TextField
            name="password"
            label="Password"
            type="password"
            autoComplete="current-password"
            required
            value={credentials.password}
            onChange={updateField}
          />
          {error && <FieldError>{error}</FieldError>}
          <SubmitButton size="lg" isPending={isPending}>
            Sign in
          </SubmitButton>
        </FieldGroup>
      </form>
    </AuthCard>
  )
}
