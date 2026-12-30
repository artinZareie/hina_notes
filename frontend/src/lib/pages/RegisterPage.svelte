<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { router } from '../router.svelte'

  let name = $state('')
  let email = $state('')
  let password = $state('')

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    router.navigate('/verify-email')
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
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Full name</span>
      <input
        type="text"
        name="name"
        bind:value={name}
        placeholder="Hina Amano"
        required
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
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
    <button type="submit" class="btn btn-accent w-full h-11 rounded-full text-sm font-medium mt-2">
      Create account
    </button>
  </form>
</AuthLayout>
