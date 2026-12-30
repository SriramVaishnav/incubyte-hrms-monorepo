import "server-only"

export function apiUrl(path: string) {
  const baseUrl = process.env.API_URL
  if (!baseUrl) {
    throw new Error("API_URL is not set")
  }
  return `${baseUrl.replace(/\/$/, "")}/api/v1/${path}`
}
