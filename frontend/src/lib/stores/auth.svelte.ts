import { api, type User } from '../api'

let user = $state<User | null>(null)
let loading = $state(true)
let pending2FA = $state(false)

export const auth = {
  get user() {
    return user
  },
  get loading() {
    return loading
  },
  get pending2FA() {
    return pending2FA
  },
  setUser(next: User | null) {
    user = next
  },
  setPending2FA(value: boolean) {
    pending2FA = value
  },
  async init() {
    loading = true
    try {
      const res = await api.me()
      user = res.user
    } catch {
      user = null
    } finally {
      loading = false
    }
  },
  async refresh() {
    try {
      const res = await api.me()
      user = res.user
      return res.user
    } catch {
      user = null
      return null
    }
  },
  async logout() {
    try {
      await api.logout()
    } finally {
      user = null
      pending2FA = false
    }
  },
}
