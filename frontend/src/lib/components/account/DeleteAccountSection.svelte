<script lang="ts">
  import { authApi } from '../../api/auth'
  import { ApiError } from '../../api/client'
  import { auth } from '../../stores/auth.svelte'
  import { router } from '../../router.svelte'

  let confirmDelete = $state(false)
  let password = $state('')
  let code = $state('')
  let busy = $state(false)
  let error = $state('')

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    error = ''
    busy = true
    try {
      const totp = auth.user?.totp_enabled ? code.trim() : undefined
      await authApi.deleteAccount(password, totp)
      auth.setUser(null)
      router.navigate('/login')
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Failed to delete account'
    } finally {
      busy = false
    }
  }
</script>

<section id="danger" class="space-y-4">
  <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
    <div>
      <h2 class="text-base font-medium text-[#f28b82]">Delete account</h2>
      <p class="mt-1 text-xs text-[#9aa0a6]">Permanently remove your account and active sessions.</p>
    </div>
    {#if !confirmDelete}
      <button
        type="button"
        onclick={() => {
          confirmDelete = true
          error = ''
        }}
        class="btn btn-sm btn-danger-subtle rounded-full h-9 px-5 text-xs font-medium shrink-0"
      >
        Delete account
      </button>
    {/if}
  </div>

  {#if confirmDelete}
    <form onsubmit={handleSubmit} class="glass-sheet rounded-2xl p-5 space-y-4">
      <p class="text-xs text-[#d2d6dc]">
        Re-enter your password{auth.user?.totp_enabled ? ' and a fresh 2FA or recovery code' : ''} to permanently delete your account.
      </p>

      {#if error}
        <p class="text-xs text-[#f28b82]">{error}</p>
      {/if}

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <label class="block">
          <span class="block text-xs text-[#9aa0a6] mb-1.5">Current password</span>
          <input
            type="password"
            bind:value={password}
            placeholder="Enter your password"
            required
            disabled={busy}
            class="input field-input w-full h-10 rounded-xl px-3.5 text-sm"
          />
        </label>

        {#if auth.user?.totp_enabled}
          <label class="block">
            <span class="block text-xs text-[#9aa0a6] mb-1.5">2FA or recovery code</span>
            <input
              type="text"
              bind:value={code}
              placeholder="000 000"
              autocomplete="one-time-code"
              required
              disabled={busy}
              class="input field-input w-full h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
            />
          </label>
        {/if}
      </div>

      <div class="flex items-center justify-end gap-2">
        <button
          type="button"
          onclick={() => {
            confirmDelete = false
            password = ''
            code = ''
            error = ''
          }}
          disabled={busy}
          class="btn btn-sm btn-subtle rounded-full h-9 px-4 text-xs font-medium"
        >
          Cancel
        </button>
        <button
          type="submit"
          disabled={busy}
          class="btn btn-sm btn-danger-subtle rounded-full h-9 px-5 text-xs font-medium"
        >
          {busy ? 'Deleting...' : 'Confirm delete'}
        </button>
      </div>
    </form>
  {/if}
</section>
