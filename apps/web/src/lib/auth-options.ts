import "server-only"

import type { AuthOptions, User } from "next-auth"
import CredentialsProvider from "next-auth/providers/credentials"

import { readError } from "@/lib/api-client"
import { EMAIL_NOT_VERIFIED } from "@/lib/auth-errors"
import { apiUrl } from "@/lib/server-env"

const SESSION_SECONDS = 12 * 60 * 60

type ApiSession = {
  token: string
  user: { id: number; name: string; email: string }
}

async function startSession(path: string, body?: unknown): Promise<User> {
  const response = await fetch(apiUrl(path), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(body ?? {}),
    cache: "no-store",
  })
  if (response.status === 403) {
    throw new Error(EMAIL_NOT_VERIFIED)
  }
  if (!response.ok) {
    const error = await readError(response)
    throw new Error(error.fields.code ? `Code ${error.fields.code}` : error.message)
  }
  const { token, user }: ApiSession = await response.json()
  return { ...user, id: String(user.id), apiToken: token }
}

export const authOptions: AuthOptions = {
  session: { strategy: "jwt", maxAge: SESSION_SECONDS },
  pages: { signIn: "/login" },
  providers: [
    CredentialsProvider({
      id: "password",
      credentials: { email: {}, password: {} },
      authorize: (credentials) =>
        startSession("auth/login", {
          email: credentials?.email,
          password: credentials?.password,
        }),
    }),
    CredentialsProvider({
      id: "email-code",
      credentials: { email: {}, password: {}, code: {} },
      authorize: (credentials) =>
        startSession("auth/verify", {
          email: credentials?.email,
          password: credentials?.password,
          code: credentials?.code,
        }),
    }),
    CredentialsProvider({
      id: "demo",
      credentials: {},
      authorize: () => startSession("auth/demo"),
    }),
  ],
  callbacks: {
    jwt: ({ token, user }) =>
      user ? { ...token, apiToken: user.apiToken } : token,
  },
}
