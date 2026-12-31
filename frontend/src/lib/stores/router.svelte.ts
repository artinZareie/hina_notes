import { navigate, route } from '../router'

export const router = {
  get path() {
    return route.pathname || '/'
  },
  get query() {
    return new URLSearchParams(route.search || window.location.search)
  },
  push(to: string) {
    return navigate(to as any)
  },
  replace(to: string) {
    return navigate(to as any, { replace: true })
  },
}
