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

<section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 py-12">
  <div class="max-w-2xl mx-auto space-y-10 pb-12">
    <div class="space-y-2">
      <h1 class="text-3xl md:text-4xl font-medium tracking-tight text-[#e8eaed]">
        What's on your mind?
      </h1>
      <p class="text-sm text-[#9aa0a6]">
        Choose a voice, set your angle, and start exploring.
      </p>
    </div>

    <form onsubmit={handleSubmit} class="space-y-9">
      {#if error}
        <p class="text-xs text-[#f28b82]">{error}</p>
      {/if}

      <div class="space-y-3">
        <div class="rounded-3xl bg-white/[0.04] focus-within:bg-white/[0.06] transition-colors px-5 py-4">
          <textarea
            bind:value={topic}
            rows="3"
            required
            disabled={creating}
            placeholder="Ask a question or paste a concept you want explained..."
            class="w-full bg-transparent text-[15px] text-[#e8eaed] placeholder-[#6e747c] leading-relaxed resize-none focus:outline-none"
          ></textarea>
          <div class="pt-3 mt-2 border-t border-white/[0.06] flex items-center justify-between gap-4">
            <input
              type="text"
              bind:value={title}
              disabled={creating}
              placeholder="Optional title"
              class="flex-1 min-w-0 bg-transparent text-xs text-[#d2d6dc] placeholder-[#6e747c] focus:outline-none"
            />
            <button
              type="submit"
              disabled={creating || !topic.trim() || !selectedPersonaId || !explanationStyle.trim()}
              class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium shrink-0"
            >
              {creating ? 'Starting...' : 'Start chat'}
            </button>
          </div>
        </div>
      </div>

      <div class="space-y-3">
        <div class="flex items-center justify-between gap-3">
          <span class="text-xs font-medium text-[#9aa0a6]">Persona</span>
          {#if personas.length > 3}
            <button
              type="button"
              onclick={() => (pickerOpen = true)}
              disabled={creating}
              class="text-xs text-[#a8c7fa] hover:text-[#d2e3fc] bg-transparent border-0 cursor-pointer transition-colors"
            >
              Browse all ({personas.length})
            </button>
          {/if}
        </div>

        {#if loadingPersonas}
          <p class="text-xs text-[#9aa0a6]">Loading personas...</p>
        {:else}
          <div class="flex flex-wrap gap-2.5">
            {#each visiblePersonas as persona (persona.id)}
              <button
                type="button"
                onclick={() => (selectedPersonaId = persona.id)}
                disabled={creating}
                class={`flex items-center gap-3 pl-2 pr-4 py-2 rounded-full transition-colors cursor-pointer border-0 text-left ${
                  selectedPersonaId === persona.id
                    ? 'bg-[#4c8df6]/20 text-[#e8eaed]'
                    : 'bg-white/[0.04] text-[#d2d6dc] hover:bg-white/[0.08]'
                }`}
              >
                <span class="w-8 h-8 rounded-full overflow-hidden shrink-0 block">
                  {@html persona.avatar_svg}
                </span>
                <span class="min-w-0">
                  <span class="block text-sm font-medium leading-tight">{persona.name}</span>
                  <span class="block text-[11px] text-[#9aa0a6] leading-tight truncate max-w-[180px]">
                    {persona.tagline}
                  </span>
                </span>
              </button>
            {/each}
          </div>

          {#if selectedPersona}
            <p class="text-xs text-[#9aa0a6] leading-relaxed pl-1">
              {selectedPersona.description}
            </p>
          {/if}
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
              class={`px-3.5 py-1.5 rounded-full text-xs border-0 transition-colors cursor-pointer ${
                explanationStyle === preset.prompt
                  ? 'bg-[#4c8df6]/20 text-[#a8c7fa] font-medium'
                  : 'bg-white/[0.04] text-[#d2d6dc] hover:bg-white/[0.08]'
              }`}
            >
              {preset.label}
            </button>
          {/each}
        </div>

        <input
          type="text"
          bind:value={explanationStyle}
          required
          disabled={creating}
          placeholder="Describe how you want this explained..."
          class="w-full bg-transparent border-0 border-b border-white/[0.1] focus:border-[#a8c7fa]/60 py-2.5 text-sm text-[#e8eaed] placeholder-[#6e747c] focus:outline-none transition-colors"
        />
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
