"use client"

import { useEffect, useState } from "react"
import { useMutation } from "@tanstack/react-query"
import { REGEXP_ONLY_DIGITS } from "input-otp"
import { Loader2Icon } from "lucide-react"
import { toast } from "sonner"

import { AuthCard } from "@/components/auth/auth-card"
import { useSignIn, type Credentials } from "@/components/auth/use-sign-in"
import { Button } from "@/components/ui/button"
import { FieldError } from "@/components/ui/field"
import {
  InputOTP,
  InputOTPGroup,
  InputOTPSlot,
} from "@/components/ui/input-otp"
import { sendJson } from "@/lib/api-client"

const CODE_LENGTH = 6
const RESEND_WAIT_SECONDS = 60

type VerifyCodeFormProps = { credentials: Credentials; onBack: () => void }

export function VerifyCodeForm({ credentials, onBack }: VerifyCodeFormProps) {
  const [code, setCode] = useState("")
  const [error, setError] = useState<string | null>(null)
  const [secondsLeft, setSecondsLeft] = useState(RESEND_WAIT_SECONDS)
  const { startSession, isPending } = useSignIn()

  useEffect(() => {
    if (secondsLeft === 0) {
      return
    }
    const timer = setTimeout(() => setSecondsLeft(secondsLeft - 1), 1_000)
    return () => clearTimeout(timer)
  }, [secondsLeft])

  const resend = useMutation({
    mutationFn: () => sendJson("auth/resend-code", "POST", credentials),
    onSuccess: () => {
      setSecondsLeft(RESEND_WAIT_SECONDS)
      setError(null)
      setCode("")
      toast.success("New code sent")
    },
    onError: (failure) => toast.error(failure.message),
  })

  async function submitCode(completeCode: string) {
    setError(null)
    const failure = await startSession("email-code", {
      ...credentials,
      code: completeCode,
    })
    if (failure) {
      setError(failure)
      setCode("")
    }
  }

  return (
    <AuthCard
      title="Check your email"
      description={
        <>
          Enter the 6-digit code sent to{" "}
          <span className="font-medium text-foreground">
            {credentials.email}
          </span>
        </>
      }
      footer={
        <button
          type="button"
          onClick={onBack}
          className="font-medium text-foreground hover:underline"
        >
          Use a different email
        </button>
      }
    >
      <InputOTP
        autoFocus
        maxLength={CODE_LENGTH}
        pattern={REGEXP_ONLY_DIGITS}
        value={code}
        onChange={setCode}
        onComplete={submitCode}
        disabled={isPending}
        aria-label="Verification code"
        containerClassName="w-full"
      >
        <InputOTPGroup className="w-full" aria-invalid={Boolean(error)}>
          {Array.from({ length: CODE_LENGTH }, (_, index) => (
            <InputOTPSlot
              key={index}
              index={index}
              className="h-12 flex-1 text-lg tabular-nums"
            />
          ))}
        </InputOTPGroup>
      </InputOTP>
      {error && <FieldError className="mt-3">{error}</FieldError>}
      <div className="mt-6 flex items-center justify-between text-sm text-muted-foreground">
        {isPending ? (
          <span className="flex items-center gap-2">
            <Loader2Icon className="size-4 animate-spin" /> Checking code
          </span>
        ) : (
          <span>Did not get it? Check spam.</span>
        )}
        <Button
          type="button"
          variant="ghost"
          size="sm"
          disabled={secondsLeft > 0 || resend.isPending || isPending}
          onClick={() => resend.mutate()}
        >
          {secondsLeft > 0 ? `Resend in ${secondsLeft}s` : "Resend code"}
        </Button>
      </div>
    </AuthCard>
  )
}
