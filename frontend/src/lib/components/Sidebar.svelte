<script lang="ts">
  import type { Snippet } from 'svelte'

  interface Props {
    open: boolean
    title?: string
    onToggle: () => void
    onTitleClick?: () => void
    headerActions?: Snippet
    children: Snippet
    footer?: Snippet
  }

  let {
    open,
    title = 'Hina Notes',
    onToggle,
    onTitleClick,
    headerActions,
    children,
    footer,
  }: Props = $props()
</script>

<aside class="rail-surface h-full flex flex-col shrink-0 overflow-hidden select-none" class:collapsed={!open}>
  <div class="h-14 px-3.5 flex items-center justify-between shrink-0">
    {#if onTitleClick}
      <button
        type="button"
        onclick={onTitleClick}
        class="text-[15px] font-medium tracking-tight text-[#e8eaed] pl-1.5 whitespace-nowrap cursor-pointer bg-transparent border-0"
      >
        {title}
      </button>
    {:else}
      <span class="text-[15px] font-medium tracking-tight text-[#e8eaed] pl-1.5 whitespace-nowrap">
        {title}
      </span>
    {/if}

    <div class="flex items-center gap-0.5">
      {#if headerActions}
        {@render headerActions()}
      {/if}
      <button
        type="button"
        onclick={onToggle}
        class="btn btn-xs btn-ghost btn-circle text-[#9aa0a6] hover:text-[#e8eaed] hover:bg-white/[0.06]"
        title="Collapse sidebar"
        aria-label="Collapse sidebar"
      >
        <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="3" y="4" width="18" height="16" rx="2"></rect>
          <line x1="9" y1="4" x2="9" y2="20"></line>
        </svg>
      </button>
    </div>
  </div>

  <div class="flex-1 flex flex-col min-h-0 overflow-hidden">
    {@render children()}
  </div>

  {#if footer}
    <div class="shrink-0">
      {@render footer()}
    </div>
  {/if}
</aside>
