<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { authApi } from '../api/auth'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  let code = $state('')
  let submitting = $state(false)
  let errorMessage = $state('')

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    errorMessage = ''
    submitting = true
    try {
      const res = await authApi.verify2FA(code.trim())
      auth.setPending2FA(false)
      if (res.user) {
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
      } else {
        await auth.refresh()
        router.navigate('/account')
      }
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Invalid verification code'
    } finally {
      submitting = false
    }
  }
</script>

<AuthLayout
  heading="Two-factor verification"
  subtitle="Enter the 6-digit code from your authenticator app or a recovery code."
  footerText="Use a different account?"
  footerLinkLabel="Back to sign in"
  footerLinkTo="/login"
>
  <form onsubmit={handleSubmit} class="mt-7 space-y-4">
    {#if errorMessage}
      <div class="rounded-xl px-3.5 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
        {errorMessage}
      </div>
    {/if}

    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Verification or recovery code</span>
      <input
        type="text"
        name="code"
        bind:value={code}
        placeholder="000 000"
        autocomplete="one-time-code"
        required
        disabled={submitting}
        class="input field-input w-full h-12 rounded-xl px-4 text-center text-lg font-mono tracking-[0.35em]"
      />
    </label>
    <button
      type="submit"
      disabled={submitting}
      class="btn btn-accent w-full h-11 rounded-full text-sm font-medium mt-2"
    >
      {submitting ? 'Verifying...' : 'Verify'}
    </button>
  </form>
</AuthLayout>
