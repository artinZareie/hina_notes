<script lang="ts">
  import { authApi } from '../../api/auth'
  import { ApiError } from '../../api/client'
  import { auth } from '../../stores/auth.svelte'

  let displayName = $state(auth.user?.name ?? '')
  let saving = $state(false)
  let message = $state('')
  let error = $state('')

  $effect(() => {
    if (auth.user && !displayName) {
      displayName = auth.user.name
    }
  })

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    message = ''
    error = ''
    saving = true
    try {
      const res = await authApi.updateName(displayName.trim())
      auth.setUser(res.user)
      displayName = res.user.name
      message = 'Profile updated'
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Failed to update profile'
    } finally {
      saving = false
    }
  }
</script>

<section id="profile" class="space-y-5">
  <div>
    <h1 class="text-lg font-medium text-[#e8eaed]">Profile</h1>
    <p class="mt-1 text-xs text-[#9aa0a6]">Manage your display name and email identity.</p>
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
        <span class="block text-xs text-[#9aa0a6] mb-1.5">Display name</span>
        <input
          type="text"
          name="name"
          bind:value={displayName}
          required
          disabled={saving}
          class="input field-input w-full h-11 rounded-xl px-4 text-sm"
        />
      </label>
      <label class="block">
        <span class="block text-xs text-[#9aa0a6] mb-1.5">Email address</span>
        <input
          type="email"
          value={auth.user?.email ?? ''}
          disabled
          class="input field-input w-full h-11 rounded-xl px-4 text-sm opacity-60"
        />
      </label>
    </div>
    <div class="flex justify-end">
      <button
        type="submit"
        disabled={saving}
        class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium"
      >
        {saving ? 'Saving...' : 'Save changes'}
      </button>
    </div>
  </form>
</section>
