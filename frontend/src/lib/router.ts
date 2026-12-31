import { createRouter, type Hooks } from 'sv-router'
import { auth } from './stores/auth.svelte'
import LoginPage from './pages/LoginPage.svelte'
import RegisterPage from './pages/RegisterPage.svelte'
import Verify2FAPage from './pages/Verify2FAPage.svelte'
import VerifyEmailPage from './pages/VerifyEmailPage.svelte'
import ConsentPage from './pages/ConsentPage.svelte'
import OnboardingPage from './pages/OnboardingPage.svelte'
import ChatPage from './pages/ChatPage.svelte'
import AccountPage from './pages/AccountPage.svelte'
import ViewsPage from './pages/ViewsPage.svelte'

let authInitPromise: Promise<void> | null = null

export function ensureAuthReady(): Promise<void> {
  if (!auth.loading) return Promise.resolve()
  if (authInitPromise) return authInitPromise

  const store = auth as Record<string, unknown>
  const methodNames = ['init', 'refresh', 'load', 'bootstrap', 'fetchMe', 'loadUser', 'checkSession']
  for (const name of methodNames) {
    if (typeof store[name] === 'function') {
      authInitPromise = Promise.resolve((store[name] as () => unknown)())
        .then(() => undefined)
        .finally(() => {
          authInitPromise = null
        })
      return authInitPromise
    }
  }

  return Promise.resolve()
}

function nextAllowedRoute(): string {
  if (auth.pending2FA) return '/verify-2fa'
  if (!auth.user) return '/login'
  if (auth.needsConsent) return '/consent'
  if (auth.needsOnboarding) return '/onboarding'
  return '/'
}

const guestOnlyHooks: Hooks = {
  async beforeLoad() {
    await ensureAuthReady()
    if (auth.pending2FA) {
      throw navigate('/verify-2fa', { replace: true })
    }
    if (auth.user) {
      throw navigate(nextAllowedRoute(), { replace: true })
    }
  },
}

const twoFactorHooks: Hooks = {
  async beforeLoad() {
    await ensureAuthReady()
    if (!auth.pending2FA) {
      throw navigate(nextAllowedRoute(), { replace: true })
    }
  },
}

const consentHooks: Hooks = {
  async beforeLoad() {
    await ensureAuthReady()
    if (auth.pending2FA) {
      throw navigate('/verify-2fa', { replace: true })
    }
    if (!auth.user) {
      throw navigate('/login', { replace: true })
    }
    if (!auth.needsConsent) {
      throw navigate(nextAllowedRoute(), { replace: true })
    }
  },
}

const onboardingHooks: Hooks = {
  async beforeLoad() {
    await ensureAuthReady()
    if (auth.pending2FA) {
      throw navigate('/verify-2fa', { replace: true })
    }
    if (!auth.user) {
      throw navigate('/login', { replace: true })
    }
    if (auth.needsConsent) {
      throw navigate('/consent', { replace: true })
    }
    if (!auth.needsOnboarding) {
      throw navigate('/', { replace: true })
    }
  },
}

const protectedAppHooks: Hooks = {
  async beforeLoad() {
    await ensureAuthReady()
    if (auth.pending2FA) {
      throw navigate('/verify-2fa', { replace: true })
    }
    if (!auth.user) {
      throw navigate('/login', { replace: true })
    }
    if (auth.needsConsent) {
      throw navigate('/consent', { replace: true })
    }
    if (auth.needsOnboarding) {
      throw navigate('/onboarding', { replace: true })
    }
  },
}

export const { p, navigate, isActive, preload, route } = createRouter({
  '/login': {
    '/': LoginPage,
    hooks: guestOnlyHooks,
  },
  '/register': {
    '/': RegisterPage,
    hooks: guestOnlyHooks,
  },
  '/verify-2fa': {
    '/': Verify2FAPage,
    hooks: twoFactorHooks,
  },
  '/verify-email': VerifyEmailPage,
  '/consent': {
    '/': ConsentPage,
    hooks: consentHooks,
  },
  '/onboarding': {
    '/': OnboardingPage,
    hooks: onboardingHooks,
  },
  '/account': {
    '/': AccountPage,
    hooks: protectedAppHooks,
  },
  '/views': {
    '/': ViewsPage,
    hooks: protectedAppHooks,
  },
  '/': {
    '/': ChatPage,
    hooks: protectedAppHooks,
  },
  '*': {
    '/': ChatPage,
    hooks: protectedAppHooks,
  },
})
