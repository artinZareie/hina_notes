import { authApi, type User } from '../api/auth'
import { profileApi, type LearnerProfile, type TermsInfo } from '../api/profile'

let user = $state<User | null>(null)
let terms = $state<TermsInfo | null>(null)
let profile = $state<LearnerProfile | null>(null)
let profileChecked = $state(false)
let loading = $state(true)
let pending2FA = $state(false)

function computeNeedsConsent(u: User | null, t: TermsInfo | null): boolean {
  if (!u || !t) return false
  return !u.terms_accepted_at || u.terms_version !== t.version
}

export const auth = {
  get user() {
    return user
  },
  get terms() {
    return terms
  },
  get profile() {
    return profile
  },
  get loading() {
    return loading
  },
  get pending2FA() {
    return pending2FA
  },
  get needsConsent() {
    return computeNeedsConsent(user, terms)
  },
  get needsProfile() {
    if (!user || computeNeedsConsent(user, terms)) return false
    return profileChecked && profile === null
  },
  setUser(next: User | null) {
    user = next
    if (!next) {
      profile = null
      profileChecked = false
    }
  },
  setProfile(next: LearnerProfile | null) {
    profile = next
    profileChecked = true
  },
  setPending2FA(value: boolean) {
    pending2FA = value
  },
  async loadProfile() {
    if (!user || computeNeedsConsent(user, terms)) {
      profile = null
      profileChecked = false
      return null
    }
    try {
      const res = await profileApi.getLearnerProfile()
      profile = res.profile
      profileChecked = true
      return res.profile
    } catch {
      profile = null
      profileChecked = true
      return null
    }
  },
  async init() {
    loading = true
    try {
      const [meRes, termsRes] = await Promise.allSettled([authApi.me(), profileApi.getTerms()])
      user = meRes.status === 'fulfilled' ? meRes.value.user : null
      terms = termsRes.status === 'fulfilled' ? termsRes.value : null
      if (user && !computeNeedsConsent(user, terms)) {
        await this.loadProfile()
      } else {
        profile = null
        profileChecked = false
      }
    } finally {
      loading = false
    }
  },
  async refresh() {
    try {
      const res = await authApi.me()
      user = res.user
      if (!computeNeedsConsent(user, terms)) {
        await this.loadProfile()
      }
      return res.user
    } catch {
      user = null
      profile = null
      profileChecked = false
      return null
    }
  },
  async loadTerms() {
    try {
      terms = await profileApi.getTerms()
      return terms
    } catch {
      return null
    }
  },
  async logout() {
    try {
      await authApi.logout()
    } finally {
      user = null
      profile = null
      profileChecked = false
      pending2FA = false
    }
  },
}
