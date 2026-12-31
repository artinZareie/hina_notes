<script lang="ts">
  import type { Persona } from '../../api/chat'

  interface Props {
    open: boolean
    personas: Persona[]
    selectedId: number | null
    onSelect: (id: number) => void
    onClose: () => void
  }

  let { open, personas, selectedId, onSelect, onClose }: Props = $props()

  let query = $state('')

  let filtered = $derived.by(() => {
    const q = query.trim().toLowerCase()
    if (!q) return personas
    return personas.filter(
      (p) =>
        p.name.toLowerCase().includes(q) ||
        p.tagline.toLowerCase().includes(q) ||
        p.description.toLowerCase().includes(q),
    )
  })

  function choose(id: number) {
    onSelect(id)
    query = ''
    onClose()
  }
</script>

{#if open}
  <div
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-sm"
    role="dialog"
    aria-modal="true"
  >
    <div class="w-full max-w-2xl glass-composer rounded-3xl p-6 space-y-4 max-h-[82vh] flex flex-col">
      <div class="flex items-center justify-between gap-4 shrink-0">
        <div>
          <h2 class="text-base font-medium text-[#e8eaed]">Personas</h2>
          <p class="text-xs text-[#9aa0a6] mt-0.5">Search and pick a persona for this chat.</p>
        </div>
        <button
          type="button"
          onclick={onClose}
          class="btn btn-xs btn-ghost btn-circle text-[#9aa0a6] hover:text-[#e8eaed]"
          aria-label="Close"
        >
          <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
            <line x1="18" y1="6" x2="6" y2="18"></line>
            <line x1="6" y1="6" x2="18" y2="18"></line>
          </svg>
        </button>
      </div>

      <label class="relative block shrink-0">
        <svg
          class="w-4 h-4 text-[#9aa0a6] absolute left-3.5 top-1/2 -translate-y-1/2 pointer-events-none"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
        >
          <circle cx="11" cy="11" r="7"></circle>
          <line x1="20" y1="20" x2="16.2" y2="16.2"></line>
        </svg>
        <input
          type="search"
          bind:value={query}
          placeholder="Search by name, tagline, or style..."
          class="input field-input w-full h-11 rounded-xl pl-10 pr-4 text-sm"
        />
      </label>

      <div class="flex-1 overflow-y-auto quiet-scroll grid grid-cols-1 sm:grid-cols-2 gap-3 pr-1">
        {#if filtered.length === 0}
          <p class="text-xs text-[#9aa0a6] col-span-full py-8 text-center">No matching personas found.</p>
        {:else}
          {#each filtered as persona (persona.id)}
            <button
              type="button"
              onclick={() => choose(persona.id)}
              class={`text-left p-4 rounded-2xl border transition-all cursor-pointer flex flex-col gap-3 ${
                selectedId === persona.id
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
        {/if}
      </div>
    </div>
  </div>
{/if}
