<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { authApi } from '../api/auth'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  let name = $state('')
  let email = $state('')
  let password = $state('')
  let submitting = $state(false)
  let errorMessage = $state('')

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    errorMessage = ''
    submitting = true
    try {
      const res = await authApi.register(name.trim(), email.trim(), password)
      auth.setUser(res.user)
      router.navigate('/verify-email')
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Unable to create account'
    } finally {
      submitting = false
    }
  }
</script>

<AuthLayout
  heading="Create account"
  subtitle="Set up your profile to start using Hina Notes."
  footerText="Already have an account?"
  footerLinkLabel="Sign in"
  footerLinkTo="/login"
>
  <form onsubmit={handleSubmit} class="mt-7 space-y-4">
    {#if errorMessage}
      <div class="rounded-xl px-3.5 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
        {errorMessage}
      </div>
    {/if}

    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Full name</span>
      <input
        type="text"
        name="name"
        bind:value={name}
        placeholder="Hina Amano"
        required
        disabled={submitting}
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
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
        placeholder="Create a strong password"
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
      {submitting ? 'Creating account...' : 'Create account'}
    </button>
  </form>
</AuthLayout>
