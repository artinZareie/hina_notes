<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { authApi } from '../api/auth'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  let email = $state('')
  let password = $state('')
  let submitting = $state(false)
  let errorMessage = $state('')

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    errorMessage = ''
    submitting = true
    try {
      const res = await authApi.login(email.trim(), password)
      if (res.requires_2fa) {
        auth.setPending2FA(true)
        router.navigate('/verify-2fa')
      } else if (res.user) {
        auth.setUser(res.user)
        if (!auth.terms) {
          await auth.loadTerms()
        }
        if (auth.needsConsent) {
          router.navigate('/consent')
        } else {
          await auth.loadProfile()
          router.navigate(auth.needsProfile ? '/onboarding' : '/chat')
        }
      }
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Unable to sign in'
    } finally {
      submitting = false
    }
  }
</script>

<AuthLayout
  heading="Sign in"
  subtitle="Continue to Hina Notes with your email and password."
  footerText="No account yet?"
  footerLinkLabel="Create account"
  footerLinkTo="/register"
>
  <form onsubmit={handleSubmit} class="mt-7 space-y-4">
    {#if errorMessage}
      <div class="rounded-xl px-3.5 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
        {errorMessage}
      </div>
    {/if}

    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Email address</span>
      <input
        type="email"
        name="email"
        bind:value={email}
        placeholder="you@example.com"
        required
        disabled={submitting}
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Password</span>
      <input
        type="password"
        name="password"
        bind:value={password}
        placeholder="Enter your password"
        required
        disabled={submitting}
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
    <button
      type="submit"
      disabled={submitting}
      class="btn btn-accent w-full h-11 rounded-full text-sm font-medium mt-2"
    >
      {submitting ? 'Signing in...' : 'Sign in'}
    </button>
  </form>
</AuthLayout>
