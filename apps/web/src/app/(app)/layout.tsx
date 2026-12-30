import { redirect } from "next/navigation"
import { getServerSession } from "next-auth"

import { AppHeader } from "@/components/layout/app-header"
import { authOptions } from "@/lib/auth-options"

export default async function AppLayout({
  children,
}: Readonly<{ children: React.ReactNode }>) {
  const session = await getServerSession(authOptions)
  if (!session?.user) {
    redirect("/login")
  }

  return (
    <>
      <AppHeader
        userName={session.user.name ?? "Account"}
        userEmail={session.user.email ?? ""}
      />
      <main className="mx-auto w-full max-w-7xl flex-1 px-4 py-8 sm:px-6">
        {children}
      </main>
    </>
  )
}
