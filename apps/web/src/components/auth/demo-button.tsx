"use client"

import { toast } from "sonner"

import { useSignIn } from "@/components/auth/use-sign-in"
import { SubmitButton } from "@/components/form/submit-button"

export function DemoButton() {
  const { startSession, isPending } = useSignIn()

  async function openDemo() {
    const error = await startSession("demo")
    if (error) {
      toast.error(error)
    }
  }

  return (
    <SubmitButton
      type="button"
      variant="outline"
      size="lg"
      className="w-full"
      isPending={isPending}
      onClick={openDemo}
    >
      Try the demo, no signup
    </SubmitButton>
  )
}
