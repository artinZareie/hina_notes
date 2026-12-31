import { request } from './client'
import type { UserMessageResult } from './auth'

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

export const profileApi = {
  getTerms() {
    return request<TermsInfo>('GET', '/api/v1/terms')
  },
  acceptConsent(version: string) {
    return request<UserMessageResult>('POST', '/api/v1/users/me/consent', { version })
  },
  getLearnerProfile() {
    return request<{ profile: LearnerProfile }>('GET', '/api/v1/users/me/profile')
  },
  upsertLearnerProfile(payload: UpsertLearnerProfilePayload) {
    return request<{ profile: LearnerProfile }>('PUT', '/api/v1/users/me/profile', payload)
  },
}
