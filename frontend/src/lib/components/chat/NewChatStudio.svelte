<script lang="ts">
  import PersonaPickerModal from './PersonaPickerModal.svelte'
  import { chatApi, type Chat, type Persona } from '../../api/chat'
  import { ApiError } from '../../api/client'

  interface Props {
    personas: Persona[]
    loadingPersonas: boolean
    onCreated: (chat: Chat) => void
  }

  let { personas, loadingPersonas, onCreated }: Props = $props()

  const stylePresets = [
    {
      label: 'Simple',
      prompt: 'Explain in plain, everyday language with zero unnecessary jargon.',
    },
    {
      label: 'Analogy',
      prompt: 'Explain using a vivid, memorable analogy from the real world.',
    },
    {
      label: 'Story',
      prompt: 'Turn the concept into a short narrative with characters and tension.',
    },
    {
      label: 'Step-by-step',
      prompt: 'Break it down into clear, numbered steps building from first principles.',
    },
    {
      label: 'Expert',
      prompt: 'Give a rigorous, technical explanation covering trade-offs and edge cases.',
    },
  ]

  let topic = $state('')
  let title = $state('')
  let selectedPersonaId = $state<number | null>(null)
  let explanationStyle = $state(stylePresets[0].prompt)
  let pickerOpen = $state(false)
  let creating = $state(false)
  let error = $state('')

  $effect(() => {
    if (selectedPersonaId === null && personas.length > 0) {
      selectedPersonaId = personas[0].id
    }
  })

  let visiblePersonas = $derived.by(() => {
    const topThree = personas.slice(0, 3)
    if (selectedPersonaId === null) return topThree
    if (topThree.some((p) => p.id === selectedPersonaId)) return topThree
    const chosen = personas.find((p) => p.id === selectedPersonaId)
    return chosen ? [chosen, ...topThree.slice(0, 2)] : topThree
  })

  let selectedPersona = $derived(personas.find((p) => p.id === selectedPersonaId) ?? null)

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    if (!selectedPersonaId) {
      error = 'Please select a persona'
      return
    }
    error = ''
    creating = true
    try {
      const res = await chatApi.createChat({
        title: title.trim() || undefined,
        topic: topic.trim(),
        persona_id: selectedPersonaId,
        explanation_style: explanationStyle.trim(),
      })
      topic = ''
      title = ''
      onCreated(res.chat)
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Unable to create chat'
    } finally {
      creating = false
    }
  }
</script>

<section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 py-8">
  <div class="max-w-3xl mx-auto space-y-8 pb-12">
    <div>
      <h1 class="text-2xl md:text-3xl font-medium tracking-tight text-[#e8eaed]">
        What's on your mind?
      </h1>
      <p class="mt-2 text-sm text-[#9aa0a6]">
        Set your topic, choose a persona, and describe the explanation style.
      </p>
    </div>

    <form onsubmit={handleSubmit} class="space-y-7">
      {#if error}
        <div class="rounded-xl px-4 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
          {error}
        </div>
      {/if}

      <div class="space-y-4">
        <label class="block">
          <span class="block text-xs text-[#9aa0a6] mb-1.5">Topic</span>
          <textarea
            bind:value={topic}
            rows="3"
            required
            disabled={creating}
            placeholder="e.g. How does Raft consensus prevent split-brain during network partitions?"
            class="textarea field-input w-full rounded-2xl px-4 py-3 text-sm leading-relaxed"
          ></textarea>
        </label>

        <label class="block">
          <span class="block text-xs text-[#9aa0a6] mb-1.5">Title (optional)</span>
          <input
            type="text"
            bind:value={title}
            disabled={creating}
            placeholder="Auto-generated from your topic if left blank"
            class="input field-input w-full h-11 rounded-xl px-4 text-sm"
          />
        </label>
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-between gap-3">
          <div class="flex items-center gap-2">
            <span class="text-xs font-medium text-[#9aa0a6]">Persona</span>
            {#if selectedPersona}
              <span class="text-xs text-[#a8c7fa]">{selectedPersona.name}</span>
            {/if}
          </div>
          {#if personas.length > 3}
            <button
              type="button"
              onclick={() => (pickerOpen = true)}
              disabled={creating}
              class="btn btn-xs btn-subtle rounded-full h-8 px-3.5 text-xs font-medium"
            >
              Browse all ({personas.length})
            </button>
          {/if}
        </div>

        {#if loadingPersonas}
          <p class="text-xs text-[#9aa0a6]">Loading personas...</p>
        {:else}
          <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
            {#each visiblePersonas as persona (persona.id)}
              <button
                type="button"
                onclick={() => (selectedPersonaId = persona.id)}
                disabled={creating}
                class={`text-left p-4 rounded-2xl border transition-all cursor-pointer flex flex-col gap-3 ${
                  selectedPersonaId === persona.id
                    ? 'bg-[#4c8df6]/15 border-[#a8c7fa]/50'
                    : 'glass-sheet border-white/[0.07] hover:border-white/[0.16]'
                }`}
              >
                <div class="flex items-center gap-3">
                  <div class="w-11 h-11 rounded-xl overflow-hidden shrink-0">
                    {@html persona.avatar_svg}
                  </div>
                  <div class="min-w-0">
                    <p class="text-sm font-medium text-[#e8eaed] truncate">{persona.name}</p>
                    <p class="text-[11px] text-[#a8c7fa] truncate">{persona.tagline}</p>
                  </div>
                </div>
                <p class="text-xs text-[#9aa0a6] leading-relaxed">{persona.description}</p>
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <div class="space-y-3">
        <span class="block text-xs font-medium text-[#9aa0a6]">Explanation style</span>
        <div class="flex flex-wrap gap-2">
          {#each stylePresets as preset (preset.label)}
            <button
              type="button"
              onclick={() => (explanationStyle = preset.prompt)}
              disabled={creating}
              class={`px-3.5 py-1.5 rounded-full text-xs border transition-colors cursor-pointer ${
                explanationStyle === preset.prompt
                  ? 'bg-[#4c8df6]/20 border-[#a8c7fa]/50 text-[#a8c7fa]'
                  : 'bg-white/[0.04] border-white/[0.08] text-[#d2d6dc] hover:bg-white/[0.08]'
              }`}
            >
              {preset.label}
            </button>
          {/each}
        </div>

        <textarea
          bind:value={explanationStyle}
          rows="2"
          required
          disabled={creating}
          placeholder="Describe how you want this explained..."
          class="textarea field-input w-full rounded-2xl px-4 py-3 text-sm"
        ></textarea>
      </div>

      <div class="flex justify-end pt-1">
        <button
          type="submit"
          disabled={creating || !topic.trim() || !selectedPersonaId || !explanationStyle.trim()}
          class="btn btn-accent h-11 px-7 rounded-full text-sm font-medium"
        >
          {creating ? 'Creating...' : 'Start chat'}
        </button>
      </div>
    </form>
  </div>
</section>

<PersonaPickerModal
  open={pickerOpen}
  {personas}
  selectedId={selectedPersonaId}
  onSelect={(id) => (selectedPersonaId = id)}
  onClose={() => (pickerOpen = false)}
/>
