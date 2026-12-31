<script lang="ts">
  import { onMount } from 'svelte'
  import { profileApi } from '../api/profile'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  let agreed = $state(false)
  let submitting = $state(false)
  let errorMessage = $state('')

  onMount(async () => {
    if (!auth.terms) {
      await auth.loadTerms()
    }
  })

  async function handleAccept(event: SubmitEvent) {
    event.preventDefault()
    if (!agreed || !auth.terms) return
    errorMessage = ''
    submitting = true
    try {
      const res = await profileApi.acceptConsent(auth.terms.version)
      if (res.user) {
        auth.setUser(res.user)
      }
      await auth.loadProfile()
      router.navigate(auth.needsProfile ? '/onboarding' : '/chat')
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Unable to record consent'
    } finally {
      submitting = false
    }
  }

  async function handleLogout() {
    await auth.logout()
    router.navigate('/login')
  }
</script>

<div class="min-h-screen w-screen flex flex-col">
  <header class="h-14 px-6 flex items-center justify-between shrink-0">
    <span class="text-[15px] font-medium tracking-tight text-[#e8eaed]">Hina Notes</span>
    <button
      type="button"
      onclick={handleLogout}
      class="btn btn-xs btn-ghost rounded-full px-3 h-8 text-xs text-[#9aa0a6] hover:text-[#e8eaed]"
    >
      Log out
    </button>
  </header>

  <main class="flex-1 flex items-center justify-center px-6 pb-16">
    <div class="w-full max-w-2xl">
      <div class="flex items-center justify-between gap-4">
        <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">
          {auth.terms?.title ?? 'Terms of Service'}
        </h1>
        {#if auth.terms?.version}
          <span class="px-2.5 py-1 rounded-full text-[11px] font-mono bg-white/[0.06] text-[#a8c7fa] shrink-0">
            v{auth.terms.version}
          </span>
        {/if}
      </div>

      <p class="mt-2 text-sm text-[#9aa0a6]">
        Please review and accept the current terms before setting up your learner profile or starting a chat.
      </p>

      <div class="mt-6 glass-sheet rounded-2xl p-5 max-h-80 overflow-y-auto quiet-scroll">
        {#if auth.terms}
          <div class="text-sm text-[#d2d6dc] leading-relaxed whitespace-pre-line">
            {auth.terms.content}
          </div>
        {:else}
          <p class="text-xs text-[#9aa0a6]">Loading terms of service...</p>
        {/if}
      </div>

      <form onsubmit={handleAccept} class="mt-6 space-y-4">
        {#if errorMessage}
          <div class="rounded-xl px-3.5 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
            {errorMessage}
          </div>
        {/if}

        <label class="flex items-start gap-3 cursor-pointer select-none">
          <input
            type="checkbox"
            bind:checked={agreed}
            disabled={submitting}
            class="checkbox checkbox-sm mt-0.5 border-white/20 checked:border-[#4c8df6] checked:bg-[#4c8df6]"
          />
          <span class="text-xs text-[#d2d6dc] leading-relaxed">
            I have read and agree to the Hina Notes Terms of Service &amp; Privacy Statement (version {auth.terms?.version ?? ''}).
          </span>
        </label>

        <div class="flex justify-end">
          <button
            type="submit"
            disabled={!agreed || submitting || !auth.terms}
            class="btn btn-accent h-11 px-7 rounded-full text-sm font-medium"
          >
            {submitting ? 'Saving...' : 'Accept & continue'}
          </button>
        </div>
      </form>
    </div>
  </main>
</div>
