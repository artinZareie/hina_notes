export interface MessageResult {
  message: string
}

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

export const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:3000').replace(/\/+$/, '')

let cachedCsrfToken: string | null = null

export function clearCsrfToken() {
  cachedCsrfToken = null
}

async function fetchCsrfToken(): Promise<string> {
  const res = await fetch(`${API_BASE}/api/v1/csrf-token`, {
    method: 'GET',
    credentials: 'include',
  })
  if (!res.ok) {
    throw new ApiError(res.status, 'Failed to fetch CSRF token')
  }
  const data = (await res.json()) as { csrf_token: string }
  cachedCsrfToken = data.csrf_token
  return cachedCsrfToken
}

export async function getCsrfToken(): Promise<string> {
  if (cachedCsrfToken) return cachedCsrfToken
  return fetchCsrfToken()
}

export async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  retried = false,
): Promise<T> {
  const headers: Record<string, string> = {}

  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }

  const isMutating = method !== 'GET' && method !== 'HEAD'
  if (isMutating) {
    headers['X-CSRF-Token'] = await getCsrfToken()
  }

  const res = await fetch(`${API_BASE}${path}`, {
    method,
    headers,
    credentials: 'include',
    body: body !== undefined ? JSON.stringify(body) : undefined,
  })

  if (res.status === 403 && isMutating && !retried) {
    const clone = res.clone()
    const payload = await clone.json().catch(() => null)
    if (payload && typeof payload.error === 'string' && payload.error.toLowerCase().includes('csrf')) {
      cachedCsrfToken = null
      return request<T>(method, path, body, true)
    }
  }

  const data = await res.json().catch(() => ({}))

  if (!res.ok) {
    const message =
      typeof data?.error === 'string' ? data.error : `Request failed (${res.status})`
    throw new ApiError(res.status, message)
  }

  return data as T
}
