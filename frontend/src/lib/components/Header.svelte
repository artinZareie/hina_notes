<script lang="ts">
  import type { Snippet } from 'svelte'

  interface Props {
    title: string
    showSidebarToggle?: boolean
    onToggleSidebar?: () => void
    actions?: Snippet
  }

  let { title, showSidebarToggle = false, onToggleSidebar, actions }: Props = $props()
</script>

<header class="h-14 px-4 flex items-center justify-between shrink-0">
  <div class="flex items-center gap-2 min-w-0">
    {#if showSidebarToggle && onToggleSidebar}
      <button
        type="button"
        onclick={onToggleSidebar}
        class="btn btn-sm btn-ghost btn-circle text-[#9aa0a6] hover:text-[#e8eaed] hover:bg-white/[0.06]"
        title="Toggle sidebar"
        aria-label="Toggle sidebar"
      >
        <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="3" y="4" width="18" height="16" rx="2"></rect>
          <line x1="9" y1="4" x2="9" y2="20"></line>
        </svg>
      </button>
    {/if}
    <span class="text-sm font-medium text-[#e8eaed] truncate">{title}</span>
  </div>

  {#if actions}
    <div class="flex items-center gap-1.5 shrink-0">
      {@render actions()}
    </div>
  {/if}
</header>
