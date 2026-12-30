export interface User {
  id: number
  email: string
  name: string
  email_verified_at: string | null
  totp_enabled: boolean
}

export interface LoginResult {
  user?: User
  requires_2fa?: boolean
}

export interface RegisterResult {
  user: User
  verification_email_sent: boolean
}

export interface TOTPSetupResult {
  secret: string
  otpauth_url: string
}

export interface TOTPEnableResult {
  message: string
  recovery_codes: string[] | null
}

export interface Verify2FAResult {
  user?: User
  verified?: boolean
}

export interface MessageResult {
  message: string
  user?: User
}

export class ApiError extends Error {
  status: number

  constructor(status: number, message: string) {
    super(message)
    this.status = status
  }
}

const API_BASE = (import.meta.env.VITE_API_BASE_URL ?? 'http://localhost:3000').replace(/\/+$/, '')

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

async function getCsrfToken(): Promise<string> {
  if (cachedCsrfToken) return cachedCsrfToken
  return fetchCsrfToken()
}

async function request<T>(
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

export const api = {
  me() {
    return request<{ user: User }>('GET', '/api/v1/users/me')
  },
  async login(email: string, password: string) {
    const res = await request<LoginResult>('POST', '/api/v1/users/auth/login', { email, password })
    clearCsrfToken()
    return res
  },
  async register(name: string, email: string, password: string) {
    const res = await request<RegisterResult>('POST', '/api/v1/users/auth/register', {
      name,
      email,
      password,
    })
    clearCsrfToken()
    return res
  },
  async logout() {
    const res = await request<MessageResult>('POST', '/api/v1/users/auth/logout')
    clearCsrfToken()
    return res
  },
  updateProfile(name: string) {
    return request<{ user: User }>('PATCH', '/api/v1/users/me', { name })
  },
  changePassword(current_password: string, new_password: string) {
    return request<MessageResult>('PUT', '/api/v1/users/me/password', {
      current_password,
      new_password,
    })
  },
  async deleteMe() {
    const res = await request<MessageResult>('DELETE', '/api/v1/users/me')
    clearCsrfToken()
    return res
  },
  verifyEmail(token: string) {
    return request<MessageResult>('POST', '/api/v1/users/auth/email/verify', { token })
  },
  resendVerificationEmail() {
    return request<MessageResult>('POST', '/api/v1/users/verify_email')
  },
  setup2FA() {
    return request<TOTPSetupResult>('POST', '/api/v1/users/auth/2fa/setup')
  },
  enable2FA(code: string) {
    return request<TOTPEnableResult>('POST', '/api/v1/users/auth/2fa/enable', { code })
  },
  async verify2FA(code: string) {
    const res = await request<Verify2FAResult>('POST', '/api/v1/users/auth/2fa/verify', { code })
    clearCsrfToken()
    return res
  },
  disable2FA() {
    return request<MessageResult>('POST', '/api/v1/users/auth/2fa/disable')
  },
}
