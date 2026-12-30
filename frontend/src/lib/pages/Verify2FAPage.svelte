<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { router } from '../router.svelte'

  let code = $state('')

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    router.navigate('/chat')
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
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Verification or recovery code</span>
      <input
        type="text"
        name="code"
        bind:value={code}
        placeholder="000 000"
        autocomplete="one-time-code"
        required
        class="input field-input w-full h-12 rounded-xl px-4 text-center text-lg font-mono tracking-[0.35em]"
      />
    </label>
    <button type="submit" class="btn btn-accent w-full h-11 rounded-full text-sm font-medium mt-2">
      Verify
    </button>
  </form>
</AuthLayout>
