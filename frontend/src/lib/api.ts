export interface Persona {
  id: number
  slug: string
  name: string
  tagline: string
  description: string
  avatar_svg: string
}

export interface Chat {
  id: number
  title: string
  topic: string
  explanation_style: string
  persona: Persona
  created_at: string
  updated_at: string
}

export interface CreateChatPayload {
  title?: string
  topic: string
  persona_id: number
  explanation_style: string
}

export interface UpdateChatPayload {
  title?: string
  persona_id?: number
  explanation_style?: string
}

export interface User {
  id: number
  email: string
  name: string
  email_verified_at: string | null
  totp_enabled: boolean
  terms_accepted_at?: string | null
  terms_version?: string
}

export interface TermsInfo {
  version: string
  title: string
  content: string
  effective_at: string
}

export interface LearnerProfile {
  user_id: number
  learning_level: string
  goals: string
  interests: string
  role: string
  background: string
  updated_at: string
}

export interface UpsertLearnerProfilePayload {
  learning_level: string
  goals: string
  interests: string
  role: string
  background: string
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
  getTerms() {
    return request<TermsInfo>('GET', '/api/v1/terms')
  },
  acceptConsent(version: string) {
    return request<MessageResult>('POST', '/api/v1/users/me/consent', { version })
  },
  getLearnerProfile() {
    return request<{ profile: LearnerProfile }>('GET', '/api/v1/users/me/profile')
  },
  upsertLearnerProfile(payload: UpsertLearnerProfilePayload) {
    return request<{ profile: LearnerProfile }>('PUT', '/api/v1/users/me/profile', payload)
  },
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
  async deleteMe(password: string, code?: string) {
    const payload = code ? { password, code } : { password }
    const res = await request<MessageResult>('DELETE', '/api/v1/users/me', payload)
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
  listPersonas() {
    return request<{ personas: Persona[] }>('GET', '/api/v1/personas')
  },
  listChats() {
    return request<{ chats: Chat[] }>('GET', '/api/v1/chats')
  },
  getChat(id: number) {
    return request<{ chat: Chat }>('GET', `/api/v1/chats/${id}`)
  },
  createChat(payload: CreateChatPayload) {
    return request<{ chat: Chat }>('POST', '/api/v1/chats', payload)
  },
  updateChat(id: number, payload: UpdateChatPayload) {
    return request<{ chat: Chat }>('PATCH', `/api/v1/chats/${id}`, payload)
  },
  deleteChat(id: number) {
    return request<MessageResult>('DELETE', `/api/v1/chats/${id}`)
  },
}
