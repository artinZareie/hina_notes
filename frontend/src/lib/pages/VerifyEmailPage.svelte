<script lang="ts">
  import { onMount } from 'svelte'
  import AuthLayout from '../components/AuthLayout.svelte'
  import { authApi } from '../api/auth'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  let checking = $state(false)
  let resending = $state(false)
  let errorMessage = $state('')
  let successMessage = $state('')

  onMount(async () => {
    const params = new URLSearchParams(window.location.search)
    const queryToken = params.get('token')
    if (!queryToken) return

    checking = true
    errorMessage = ''
    try {
      const res = await authApi.verifyEmail(queryToken.trim())
      if (res.user) {
        auth.setUser(res.user)
      }
      successMessage = res.message || 'Email verified'
      router.navigate(auth.user ? '/chat' : '/login')
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Unable to verify email'
    } finally {
      checking = false
    }
  })

  async function handleCheckStatus() {
    errorMessage = ''
    successMessage = ''
    checking = true
    try {
      const updated = await auth.refresh()
      if (updated?.email_verified_at) {
        router.navigate('/chat')
      } else {
        errorMessage = 'Email is not verified yet. Click the link in your inbox first.'
      }
    } finally {
      checking = false
    }
  }

  async function handleResend() {
    errorMessage = ''
    successMessage = ''
    resending = true
    try {
      const res = await authApi.resendVerificationEmail()
      successMessage = res.message || 'Verification email sent'
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Unable to resend verification email'
    } finally {
      resending = false
    }
  }
</script>

<AuthLayout
  heading="Check your inbox"
  subtitle={auth.user
    ? `We sent a verification link to ${auth.user.email}. Click the link in that email to verify your account.`
    : 'Click the verification link we sent to your email address to activate your account.'}
  footerText={auth.user ? 'Skip for now?' : 'Already verified?'}
  footerLinkLabel={auth.user ? 'Open chat' : 'Sign in'}
  footerLinkTo={auth.user ? '/chat' : '/login'}
>
  <div class="mt-7 space-y-3.5">
    {#if errorMessage}
      <div class="rounded-xl px-3.5 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
        {errorMessage}
      </div>
    {/if}

    {#if successMessage}
      <div class="rounded-xl px-3.5 py-2.5 text-xs bg-[#81c995]/10 text-[#81c995] border border-[#81c995]/25">
        {successMessage}
      </div>
    {/if}

    {#if auth.user}
      <button
        type="button"
        onclick={handleCheckStatus}
        disabled={checking}
        class="btn btn-accent w-full h-11 rounded-full text-sm font-medium"
      >
        {checking ? 'Checking...' : "I've verified my email"}
      </button>

      {#if !auth.user.email_verified_at}
        <button
          type="button"
          onclick={handleResend}
          disabled={resending}
          class="btn btn-subtle w-full h-11 rounded-full text-xs font-medium"
        >
          {resending ? 'Sending...' : 'Resend verification email'}
        </button>
      {/if}
    {/if}
  </div>
</AuthLayout>
