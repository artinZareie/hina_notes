import { clearCsrfToken, request, type MessageResult } from './client'

export interface User {
  id: number
  email: string
  name: string
  email_verified_at: string | null
  totp_enabled: boolean
  terms_accepted_at?: string | null
  terms_version?: string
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

export interface UserMessageResult extends MessageResult {
  user?: User
}

export const authApi = {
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
  updateName(name: string) {
    return request<{ user: User }>('PATCH', '/api/v1/users/me', { name })
  },
  changePassword(current_password: string, new_password: string) {
    return request<MessageResult>('PUT', '/api/v1/users/me/password', {
      current_password,
      new_password,
    })
  },
  async deleteAccount(password: string, code?: string) {
    const payload = code ? { password, code } : { password }
    const res = await request<MessageResult>('DELETE', '/api/v1/users/me', payload)
    clearCsrfToken()
    return res
  },
  verifyEmail(token: string) {
    return request<UserMessageResult>('POST', '/api/v1/users/auth/email/verify', { token })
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
  disable2FA(password: string, code: string) {
    return request<MessageResult>('POST', '/api/v1/users/auth/2fa/disable', { password, code })
  },
}
