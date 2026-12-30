"use client"

import { useEffect, useState } from "react"
import { signIn } from "next-auth/react"
import { toast } from "sonner"

const SLOW_SERVER_DELAY = 5_000

export type Credentials = { email: string; password: string }

export function useSlowServerNotice(isPending: boolean) {
  useEffect(() => {
    if (!isPending) {
      return
    }
    const timer = setTimeout(
      () =>
        toast.info("Waking up the server", {
          id: "slow-server",
          description: "The free host sleeps when idle. This can take a minute.",
        }),
      SLOW_SERVER_DELAY
    )
    return () => {
      clearTimeout(timer)
      toast.dismiss("slow-server")
    }
  }, [isPending])
}

export function useSignIn() {
  const [isPending, setIsPending] = useState(false)
  useSlowServerNotice(isPending)

  async function startSession(
    provider: "password" | "email-code" | "demo",
    credentials: Partial<Credentials & { code: string }> = {}
  ): Promise<string | null> {
    setIsPending(true)
    try {
      const result = await signIn(provider, { ...credentials, redirect: false })
      if (!result?.ok || result.error) {
        setIsPending(false)
        return result?.error ?? "Could not sign in"
      }
      window.location.replace("/insights")
      return null
    } catch {
      setIsPending(false)
      return "The server could not be reached"
    }
  }

  return { startSession, isPending }
}
