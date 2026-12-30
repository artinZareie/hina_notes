export type RoutePath =
  | '/'
  | '/chat'
  | '/account'
  | '/consent'
  | '/onboarding'
  | '/login'
  | '/register'
  | '/verify-2fa'
  | '/verify-email'
  | '/views'

const validRoutes: ReadonlySet<string> = new Set([
  '/',
  '/chat',
  '/account',
  '/consent',
  '/onboarding',
  '/login',
  '/register',
  '/verify-2fa',
  '/verify-email',
  '/views',
])

function resolvePath(raw: string): RoutePath {
  const clean = raw.replace(/\/+$/, '') || '/'
  return (validRoutes.has(clean) ? clean : '/chat') as RoutePath
}

let currentPath = $state<RoutePath>(resolvePath(window.location.pathname))

window.addEventListener('popstate', () => {
  currentPath = resolvePath(window.location.pathname)
})

export const router = {
  get path(): RoutePath {
    return currentPath
  },
  navigate(to: RoutePath) {
    if (to === currentPath) return
    window.history.pushState({}, '', to)
    currentPath = to
  },
}
