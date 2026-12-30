<script lang="ts">
  import AuthLayout from '../components/AuthLayout.svelte'
  import { router } from '../router.svelte'

  let token = $state('')

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    router.navigate('/chat')
  }
</script>

<AuthLayout
  heading="Verify your email"
  subtitle="Paste the token sent to hina@example.com or open the link from your inbox."
  footerText="Already verified?"
  footerLinkLabel="Sign in"
  footerLinkTo="/login"
>
  <form onsubmit={handleSubmit} class="mt-7 space-y-3.5">
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Verification token</span>
      <input
        type="text"
        name="token"
        bind:value={token}
        placeholder="Paste verification token"
        required
        class="input field-input w-full h-11 rounded-xl px-4 text-sm font-mono"
      />
    </label>
    <button type="submit" class="btn btn-accent w-full h-11 rounded-full text-sm font-medium">
      Confirm email
    </button>
    <button type="button" class="btn btn-subtle w-full h-11 rounded-full text-xs font-medium">
      Resend verification email
    </button>
  </form>
</AuthLayout>
