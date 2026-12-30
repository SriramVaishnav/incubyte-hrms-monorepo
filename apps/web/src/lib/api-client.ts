export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
    readonly fields: Record<string, string> = {}
  ) {
    super(message)
    this.name = "ApiError"
  }
}

type ErrorBody = { error?: string; fields?: Record<string, string> }

export async function readError(response: Response): Promise<ApiError> {
  const body: ErrorBody = await response.json().catch(() => ({}))
  return new ApiError(
    body.error ?? "The server could not be reached",
    response.status,
    body.fields
  )
}

export async function apiRequest<Result>(
  path: string,
  init?: RequestInit
): Promise<Result> {
  const response = await fetch(`/api/hrms/${path}`, init)
  if (!response.ok) {
    throw await readError(response)
  }
  return response.status === 204 ? (undefined as Result) : response.json()
}

export function sendJson<Result>(
  path: string,
  method: "POST" | "PUT",
  body?: unknown
) {
  return apiRequest<Result>(path, {
    method,
    headers: { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  })
}
