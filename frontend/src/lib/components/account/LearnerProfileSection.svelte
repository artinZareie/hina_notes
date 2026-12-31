<script lang="ts">
  import { onMount } from 'svelte'
  import { profileApi } from '../../api/profile'
  import { ApiError } from '../../api/client'
  import { auth } from '../../stores/auth.svelte'

  let learningLevel = $state('intermediate')
  let goals = $state('')
  let interests = $state('')
  let role = $state('')
  let background = $state('')
  let loading = $state(true)
  let saving = $state(false)
  let message = $state('')
  let error = $state('')

  onMount(async () => {
    loading = true
    try {
      const res = await profileApi.getLearnerProfile()
      learningLevel = res.profile.learning_level || 'intermediate'
      goals = res.profile.goals
      interests = res.profile.interests
      role = res.profile.role
      background = res.profile.background
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 404)) {
        error = err instanceof ApiError ? err.message : 'Unable to load learner profile'
      }
    } finally {
      loading = false
    }
  })

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    message = ''
    error = ''
    saving = true
    try {
      const res = await profileApi.upsertLearnerProfile({
        learning_level: learningLevel,
        goals: goals.trim(),
        interests: interests.trim(),
        role: role.trim(),
        background: background.trim(),
      })
      auth.setProfile(res.profile)
      learningLevel = res.profile.learning_level
      goals = res.profile.goals
      interests = res.profile.interests
      role = res.profile.role
      background = res.profile.background
      message = 'Learner profile saved'
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Failed to save learner profile'
    } finally {
      saving = false
    }
  }
</script>

<section id="learner-profile" class="space-y-5">
  <div>
    <h2 class="text-lg font-medium text-[#e8eaed]">Learner Profile</h2>
    <p class="mt-1 text-xs text-[#9aa0a6]">Tailor explanations to your level, goals, interests, and background.</p>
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
        <span class="block text-xs text-[#9aa0a6] mb-1.5">Learning level</span>
        <select
          bind:value={learningLevel}
          disabled={loading || saving}
          class="select field-input w-full h-11 rounded-xl px-4 text-sm"
        >
          <option value="beginner">Beginner</option>
          <option value="intermediate">Intermediate</option>
          <option value="advanced">Advanced</option>
          <option value="expert">Expert</option>
        </select>
      </label>
      <label class="block">
        <span class="block text-xs text-[#9aa0a6] mb-1.5">Role</span>
        <input
          type="text"
          bind:value={role}
          placeholder="e.g. Student"
          disabled={loading || saving}
          class="input field-input w-full h-11 rounded-xl px-4 text-sm"
        />
      </label>
    </div>
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Learning goals</span>
      <input
        type="text"
        bind:value={goals}
        placeholder="e.g. Understand distributed systems"
        disabled={loading || saving}
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Interests</span>
      <input
        type="text"
        bind:value={interests}
        placeholder="e.g. Systems programming, chess"
        disabled={loading || saving}
        class="input field-input w-full h-11 rounded-xl px-4 text-sm"
      />
    </label>
    <label class="block">
      <span class="block text-xs text-[#9aa0a6] mb-1.5">Background</span>
      <textarea
        bind:value={background}
        rows="3"
        placeholder="Briefly describe your prior experience..."
        disabled={loading || saving}
        class="textarea field-input w-full rounded-xl px-4 py-3 text-sm"
      ></textarea>
    </label>
    <div class="flex justify-end">
      <button
        type="submit"
        disabled={loading || saving}
        class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium"
      >
        {saving ? 'Saving...' : 'Save learner profile'}
      </button>
    </div>
  </form>
</section>
