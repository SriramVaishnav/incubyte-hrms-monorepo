"use client"

import { useState, type ReactNode } from "react"
import {
  MutationCache,
  QueryCache,
  QueryClient,
  QueryClientProvider,
} from "@tanstack/react-query"
import { signOut } from "next-auth/react"
import { ThemeProvider } from "next-themes"

import { Toaster } from "@/components/ui/sonner"
import { TooltipProvider } from "@/components/ui/tooltip"
import { ApiError } from "@/lib/api-client"

const MAX_RETRIES = 2

function shouldRetry(failureCount: number, error: Error) {
  const isClientError = error instanceof ApiError && error.status < 500
  return !isClientError && failureCount < MAX_RETRIES
}

function endExpiredSession(error: Error) {
  if (error instanceof ApiError && error.status === 401) {
    void signOut({ callbackUrl: "/login" })
  }
}

export function Providers({ children }: { children: ReactNode }) {
  const [queryClient] = useState(
    () =>
      new QueryClient({
        queryCache: new QueryCache({ onError: endExpiredSession }),
        mutationCache: new MutationCache({ onError: endExpiredSession }),
        defaultOptions: {
          queries: { staleTime: 30_000, retry: shouldRetry },
        },
      })
  )

  return (
    <ThemeProvider
      attribute="class"
      defaultTheme="system"
      enableSystem
      disableTransitionOnChange
    >
      <QueryClientProvider client={queryClient}>
        <TooltipProvider>{children}</TooltipProvider>
        <Toaster
          position="bottom-right"
          offset={{ bottom: 56, right: 24 }}
          mobileOffset={{ bottom: 56 }}
        />
      </QueryClientProvider>
    </ThemeProvider>
  )
}
