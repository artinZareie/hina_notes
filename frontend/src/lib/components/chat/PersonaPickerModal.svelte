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
    class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/65 backdrop-blur-md"
    role="dialog"
    aria-modal="true"
  >
    <div class="w-full max-w-xl rounded-3xl bg-[#1a1c20]/95 p-6 space-y-4 max-h-[80vh] flex flex-col shadow-2xl">
      <div class="flex items-center justify-between gap-4 shrink-0">
        <h2 class="text-base font-medium text-[#e8eaed]">Personas</h2>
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
          class="w-4 h-4 text-[#9aa0a6] absolute left-4 top-1/2 -translate-y-1/2 pointer-events-none"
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
          placeholder="Search personas..."
          class="w-full h-11 rounded-full bg-white/[0.05] pl-11 pr-4 text-sm text-[#e8eaed] placeholder-[#6e747c] border-0 focus:outline-none focus:bg-white/[0.08] transition-colors"
        />
      </label>

      <div class="flex-1 overflow-y-auto quiet-scroll divide-y divide-white/[0.06] pr-1">
        {#if filtered.length === 0}
          <p class="text-xs text-[#9aa0a6] py-8 text-center">No matching personas found.</p>
        {:else}
          {#each filtered as persona (persona.id)}
            <button
              type="button"
              onclick={() => choose(persona.id)}
              class={`w-full text-left py-3.5 px-3 transition-colors cursor-pointer border-0 flex items-start gap-3.5 rounded-2xl ${
                selectedId === persona.id
                  ? 'bg-[#4c8df6]/15'
                  : 'bg-transparent hover:bg-white/[0.04]'
              }`}
            >
              <div class="w-10 h-10 rounded-full overflow-hidden shrink-0 mt-0.5">
                {@html persona.avatar_svg}
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-baseline gap-2">
                  <p class="text-sm font-medium text-[#e8eaed] truncate">{persona.name}</p>
                  <p class="text-[11px] text-[#a8c7fa]/85 truncate">{persona.tagline}</p>
                </div>
                <p class="text-xs text-[#9aa0a6] leading-relaxed mt-0.5">{persona.description}</p>
              </div>
            </button>
          {/each}
        {/if}
      </div>
    </div>
  </div>
{/if}
