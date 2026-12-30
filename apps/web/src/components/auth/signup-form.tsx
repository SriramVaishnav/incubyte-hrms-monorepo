"use client"

import { useState } from "react"
import { zodResolver } from "@hookform/resolvers/zod"
import { useMutation } from "@tanstack/react-query"
import Link from "next/link"
import { useForm } from "react-hook-form"
import { z } from "zod"

import { AuthCard } from "@/components/auth/auth-card"
import { useSlowServerNotice } from "@/components/auth/use-sign-in"
import { VerifyCodeForm } from "@/components/auth/verify-code-form"
import { SubmitButton } from "@/components/form/submit-button"
import { TextField } from "@/components/form/text-field"
import { FieldError, FieldGroup } from "@/components/ui/field"
import { sendJson } from "@/lib/api-client"
import { applyServerErrors } from "@/lib/form-errors"

const signupSchema = z.object({
  name: z.string().trim().min(1, "Enter your name").max(80, "Name is too long"),
  email: z.email("Enter a valid email"),
  password: z.string().min(8, "Use at least 8 characters").max(72, "Password is too long"),
})

type SignupValues = z.infer<typeof signupSchema>

export function SignupForm() {
  const [isCodeSent, setIsCodeSent] = useState(false)
  const form = useForm<SignupValues>({
    resolver: zodResolver(signupSchema),
    defaultValues: { name: "", email: "", password: "" },
  })
  const { errors } = form.formState

  const signup = useMutation({
    mutationFn: (values: SignupValues) => sendJson("auth/signup", "POST", values),
    onSuccess: () => setIsCodeSent(true),
    onError: (error) => applyServerErrors(error, form.setError),
  })
  useSlowServerNotice(signup.isPending)

  if (isCodeSent) {
    return (
      <VerifyCodeForm
        credentials={form.getValues()}
        onBack={() => setIsCodeSent(false)}
      />
    )
  }

  return (
    <AuthCard
      title="Create your account"
      description="We will email you a code to verify your address."
      footer={
        <>
          Already have an account?{" "}
          <Link
            href="/login"
            className="font-medium text-foreground hover:underline"
          >
            Sign in
          </Link>
        </>
      }
    >
      <form
        noValidate
        onSubmit={form.handleSubmit((values) => signup.mutate(values))}
      >
        <FieldGroup>
          <TextField
            label="Full name"
            autoComplete="name"
            error={errors.name?.message}
            {...form.register("name")}
          />
          <TextField
            label="Work email"
            type="email"
            autoComplete="email"
            error={errors.email?.message}
            {...form.register("email")}
          />
          <TextField
            label="Password"
            type="password"
            autoComplete="new-password"
            hint="At least 8 characters"
            error={errors.password?.message}
            {...form.register("password")}
          />
          {errors.root && <FieldError>{errors.root.message}</FieldError>}
          <SubmitButton size="lg" isPending={signup.isPending}>
            Create account
          </SubmitButton>
        </FieldGroup>
      </form>
    </AuthCard>
  )
}
