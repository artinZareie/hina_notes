<script lang="ts">
  import { profileApi } from '../api/profile'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  const roleOptions = [
    { value: 'Student', desc: 'High school, undergraduate, or graduate learner' },
    { value: 'Professor', desc: 'Faculty, lecturer, or academic instructor' },
    { value: 'Researcher', desc: 'Scientist, PhD candidate, or R&D specialist' },
    { value: 'Software Engineer', desc: 'Developer, architect, or technical builder' },
    { value: 'Self-Learner', desc: 'Independent curiosity-driven explorer' },
    { value: 'Other', desc: 'Specify your own title or role' },
  ]

  const levelOptions = [
    { value: 'beginner', label: 'Beginner', desc: 'Plain language, intuition first, minimal jargon' },
    { value: 'intermediate', label: 'Intermediate', desc: 'Balanced depth with practical examples' },
    { value: 'advanced', label: 'Advanced', desc: 'Technical rigor, trade-offs, and edge cases' },
    { value: 'expert', label: 'Expert', desc: 'Dense, formal, and research-grade explanations' },
  ]

  const interestSuggestions = [
    'Computer Science',
    'Mathematics',
    'Physics',
    'Systems & Compilers',
    'AI & Machine Learning',
    'Biology',
    'Economics',
    'Philosophy',
    'History',
    'Design',
  ]

  let step = $state(1)
  const totalSteps = 4

  let selectedRole = $state('Student')
  let customRole = $state('')
  let learningLevel = $state('intermediate')
  let goals = $state('')
  let selectedInterests = $state<string[]>([])
  let customInterests = $state('')
  let background = $state('')

  let submitting = $state(false)
  let errorMessage = $state('')

  let resolvedRole = $derived(
    selectedRole === 'Other' ? customRole.trim() : selectedRole,
  )

  let resolvedInterests = $derived.by(() => {
    const extra = customInterests
      .split(',')
      .map((s) => s.trim())
      .filter(Boolean)
    return Array.from(new Set([...selectedInterests, ...extra])).join(', ')
  })

  let canProceed = $derived.by(() => {
    if (step === 1) return resolvedRole.length > 0
    if (step === 2) return learningLevel.length > 0
    return true
  })

  function toggleInterest(tag: string) {
    if (selectedInterests.includes(tag)) {
      selectedInterests = selectedInterests.filter((t) => t !== tag)
    } else {
      selectedInterests = [...selectedInterests, tag]
    }
  }

  function nextStep() {
    if (!canProceed) return
    errorMessage = ''
    if (step < totalSteps) {
      step += 1
    }
  }

  function prevStep() {
    errorMessage = ''
    if (step > 1) {
      step -= 1
    }
  }

  async function handleComplete(event: SubmitEvent) {
    event.preventDefault()
    if (!resolvedRole) {
      errorMessage = 'Please choose or enter your title'
      step = 1
      return
    }
    errorMessage = ''
    submitting = true
    try {
      const res = await profileApi.upsertLearnerProfile({
        learning_level: learningLevel,
        role: resolvedRole,
        goals: goals.trim(),
        interests: resolvedInterests,
        background: background.trim(),
      })
      auth.setProfile(res.profile)
      router.navigate('/chat')
    } catch (err) {
      errorMessage = err instanceof ApiError ? err.message : 'Unable to save learner profile'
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
      <div class="flex items-center justify-between text-xs text-[#9aa0a6] mb-3">
        <span>Step {step} of {totalSteps}</span>
        <span>Learner Profile Setup</span>
      </div>

      <div class="w-full h-1 rounded-full bg-white/[0.07] overflow-hidden mb-8">
        <div
          class="h-full bg-[#4c8df6] transition-all duration-300"
          style="width: {(step / totalSteps) * 100}%"
        ></div>
      </div>

      {#if errorMessage}
        <div class="mb-5 rounded-xl px-4 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
          {errorMessage}
        </div>
      {/if}

      <form onsubmit={handleComplete} class="space-y-6">
        {#if step === 1}
          <div class="space-y-2">
            <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">What best describes you?</h1>
            <p class="text-sm text-[#9aa0a6]">We use your title to frame analogies and examples naturally.</p>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {#each roleOptions as option (option.value)}
              <button
                type="button"
                onclick={() => (selectedRole = option.value)}
                class={`text-left p-4 rounded-2xl border transition-all cursor-pointer ${
                  selectedRole === option.value
                    ? 'bg-[#4c8df6]/15 border-[#a8c7fa]/50'
                    : 'glass-sheet border-white/[0.07]'
                }`}
              >
                <p class="text-sm font-medium text-[#e8eaed]">{option.value}</p>
                <p class="text-xs text-[#9aa0a6] mt-1">{option.desc}</p>
              </button>
            {/each}
          </div>

          {#if selectedRole === 'Other'}
            <label class="block">
              <span class="block text-xs text-[#9aa0a6] mb-1.5">Your title or role</span>
              <input
                type="text"
                bind:value={customRole}
                placeholder="e.g. Medical Resident, Product Designer"
                required
                class="input field-input w-full h-11 rounded-xl px-4 text-sm"
              />
            </label>
          {/if}
        {:else if step === 2}
          <div class="space-y-2">
            <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">Choose your learning level</h1>
            <p class="text-sm text-[#9aa0a6]">You can change this any time in Account Settings.</p>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            {#each levelOptions as opt (opt.value)}
              <button
                type="button"
                onclick={() => (learningLevel = opt.value)}
                class={`text-left p-4 rounded-2xl border transition-all cursor-pointer ${
                  learningLevel === opt.value
                    ? 'bg-[#4c8df6]/15 border-[#a8c7fa]/50'
                    : 'glass-sheet border-white/[0.07]'
                }`}
              >
                <p class="text-sm font-medium text-[#e8eaed]">{opt.label}</p>
                <p class="text-xs text-[#9aa0a6] mt-1">{opt.desc}</p>
              </button>
            {/each}
          </div>
        {:else if step === 3}
          <div class="space-y-2">
            <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">Goals &amp; interests</h1>
            <p class="text-sm text-[#9aa0a6]">Pick topics you enjoy so explanations can draw from familiar domains.</p>
          </div>

          <div class="space-y-4">
            <label class="block">
              <span class="block text-xs text-[#9aa0a6] mb-1.5">What are you trying to learn?</span>
              <input
                type="text"
                bind:value={goals}
                placeholder="e.g. Master distributed systems, prepare for exams"
                class="input field-input w-full h-11 rounded-xl px-4 text-sm"
              />
            </label>

            <div>
              <span class="block text-xs text-[#9aa0a6] mb-2">Interests</span>
              <div class="flex flex-wrap gap-2">
                {#each interestSuggestions as tag (tag)}
                  <button
                    type="button"
                    onclick={() => toggleInterest(tag)}
                    class={`px-3.5 py-1.5 rounded-full text-xs border transition-colors cursor-pointer ${
                      selectedInterests.includes(tag)
                        ? 'bg-[#4c8df6]/20 border-[#a8c7fa]/50 text-[#a8c7fa]'
                        : 'bg-white/[0.04] border-white/[0.08] text-[#d2d6dc]'
                    }`}
                  >
                    {tag}
                  </button>
                {/each}
              </div>
            </div>

            <label class="block">
              <span class="block text-xs text-[#9aa0a6] mb-1.5">Additional interests (comma-separated)</span>
              <input
                type="text"
                bind:value={customInterests}
                placeholder="e.g. Chess, Music theory, Embedded hardware"
                class="input field-input w-full h-11 rounded-xl px-4 text-sm"
              />
            </label>
          </div>
        {:else}
          <div class="space-y-2">
            <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">Your background</h1>
            <p class="text-sm text-[#9aa0a6]">Optional context about what you already know.</p>
          </div>

          <label class="block">
            <span class="block text-xs text-[#9aa0a6] mb-1.5">Prior experience</span>
            <textarea
              bind:value={background}
              rows="4"
              placeholder="e.g. Comfortable with C++ and linear algebra, new to quantum computing..."
              disabled={submitting}
              class="textarea field-input w-full rounded-2xl px-4 py-3 text-sm"
            ></textarea>
          </label>

          <div class="glass-sheet rounded-2xl p-4 grid grid-cols-1 sm:grid-cols-3 gap-3 text-xs">
            <div>
              <span class="text-[#9aa0a6] block">Title</span>
              <span class="text-[#e8eaed] font-medium">{resolvedRole}</span>
            </div>
            <div>
              <span class="text-[#9aa0a6] block">Level</span>
              <span class="text-[#e8eaed] font-medium capitalize">{learningLevel}</span>
            </div>
            <div>
              <span class="text-[#9aa0a6] block">Interests</span>
              <span class="text-[#e8eaed] font-medium truncate block">{resolvedInterests || 'None selected'}</span>
            </div>
          </div>
        {/if}

        <div class="pt-2 flex items-center justify-between">
          {#if step > 1}
            <button
              type="button"
              onclick={prevStep}
              disabled={submitting}
              class="btn btn-subtle h-11 px-6 rounded-full text-sm font-medium"
            >
              Back
            </button>
          {:else}
            <div></div>
          {/if}

          {#if step < totalSteps}
            <button
              type="button"
              onclick={nextStep}
              disabled={!canProceed}
              class="btn btn-accent h-11 px-7 rounded-full text-sm font-medium"
            >
              Continue
            </button>
          {:else}
            <button
              type="submit"
              disabled={submitting}
              class="btn btn-accent h-11 px-7 rounded-full text-sm font-medium"
            >
              {submitting ? 'Saving profile...' : 'Complete setup'}
            </button>
          {/if}
        </div>
      </form>
    </div>
  </main>
</div>
