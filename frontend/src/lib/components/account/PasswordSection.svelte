<script lang="ts">
  import { authApi } from '../../api/auth'
  import { ApiError } from '../../api/client'

  let currentPassword = $state('')
  let newPassword = $state('')
  let saving = $state(false)
  let message = $state('')
  let error = $state('')

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    message = ''
    error = ''
    saving = true
    try {
      const res = await authApi.changePassword(currentPassword, newPassword)
      currentPassword = ''
      newPassword = ''
      message = res.message || 'Password updated'
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Failed to update password'
    } finally {
      saving = false
    }
  }
</script>

<section id="password" class="space-y-5">
  <div>
    <h2 class="text-lg font-medium text-[#e8eaed]">Password</h2>
    <p class="mt-1 text-xs text-[#9aa0a6]">Change your current account password.</p>
  </div>
  <form onsubmit={handleSubmit} class="space-y-4">
    {#if message}
      <p class="text-xs text-[#81c995]">{message}</p>
    {/if}
    {#if error}
      <p class="text-xs text-[#f28b82]">{error}</p>
    {/if}
    <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
      <label class="block">
        <span class="block text-xs text-[#9aa0a6] mb-1.5">Current password</span>
        <input
          type="password"
          name="current_password"
          bind:value={currentPassword}
          placeholder="Current password"
          required
          disabled={saving}
          class="input field-input w-full h-11 rounded-xl px-4 text-sm"
        />
      </label>
      <label class="block">
        <span class="block text-xs text-[#9aa0a6] mb-1.5">New password</span>
        <input
          type="password"
          name="new_password"
          bind:value={newPassword}
          placeholder="New password"
          required
          disabled={saving}
          class="input field-input w-full h-11 rounded-xl px-4 text-sm"
        />
      </label>
    </div>
    <div class="flex justify-end">
      <button
        type="submit"
        disabled={saving}
        class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium"
      >
        {saving ? 'Updating...' : 'Update password'}
      </button>
    </div>
  </form>
</section>
