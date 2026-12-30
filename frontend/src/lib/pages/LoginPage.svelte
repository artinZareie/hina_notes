<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { router } from '../router.svelte'

  let email = $state('')
  let password = $state('')

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    router.navigate('/verify-2fa')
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
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Email address</span>
      <input
        type="email"
        name="email"
        bind:value={email}
        placeholder="you@example.com"
        required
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
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
    <button type="submit" class="btn btn-accent w-full h-11 rounded-full text-sm font-medium mt-2">
      Sign in
    </button>
  </form>
</AuthLayout>
