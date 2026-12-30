import { getToken } from "next-auth/jwt"
import { NextResponse, type NextRequest } from "next/server"

const GUEST_PATHS = new Set(["/login", "/signup"])

export async function proxy(request: NextRequest) {
  const isSignedIn = Boolean(await getToken({ req: request }))
  const isGuestPath = GUEST_PATHS.has(request.nextUrl.pathname)

  if (isSignedIn && isGuestPath) {
    return NextResponse.redirect(new URL("/insights", request.url))
  }
  if (!isSignedIn && !isGuestPath) {
    return NextResponse.redirect(new URL("/login", request.url))
  }
  return NextResponse.next()
}

export const config = {
  matcher: ["/", "/login", "/signup", "/insights/:path*", "/employees/:path*"],
}
