import { getToken } from "next-auth/jwt"
import { NextResponse, type NextRequest } from "next/server"

import { apiUrl } from "@/lib/server-env"

export const maxDuration = 60

const PUBLIC_PATHS = new Set(["auth/signup", "auth/resend-code"])
const FORWARDED_HEADERS = ["content-type", "content-disposition"]

type RouteContext = { params: Promise<{ path: string[] }> }

function pickHeaders(source: Headers) {
  const picked = new Headers()
  for (const name of FORWARDED_HEADERS) {
    const value = source.get(name)
    if (value) {
      picked.set(name, value)
    }
  }
  return picked
}

async function forward(request: NextRequest, { params }: RouteContext) {
  const path = (await params).path.map(encodeURIComponent).join("/")
  const isPublic = PUBLIC_PATHS.has(path)
  const session = await getToken({ req: request })

  if (!isPublic && (!session || path.startsWith("auth/"))) {
    return NextResponse.json({ error: "Sign in to continue" }, { status: 401 })
  }

  const headers = pickHeaders(request.headers)
  if (session) {
    headers.set("Authorization", `Bearer ${session.apiToken}`)
  }

  try {
    const response = await fetch(apiUrl(path) + request.nextUrl.search, {
      method: request.method,
      headers,
      body: request.method === "GET" ? undefined : await request.arrayBuffer(),
      cache: "no-store",
    })
    return new NextResponse(response.body, {
      status: response.status,
      headers: pickHeaders(response.headers),
    })
  } catch {
    return NextResponse.json(
      { error: "The server could not be reached" },
      { status: 502 }
    )
  }
}

export { forward as GET, forward as POST, forward as PUT }
