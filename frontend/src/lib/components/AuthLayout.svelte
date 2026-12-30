<script lang="ts">
  import type { Snippet } from 'svelte'
  import { router, type RoutePath } from '../router.svelte'

  interface Props {
    heading: string
    subtitle: string
    footerText: string
    footerLinkLabel: string
    footerLinkTo: RoutePath
    children: Snippet
  }

  let { heading, subtitle, footerText, footerLinkLabel, footerLinkTo, children }: Props = $props()
</script>

<div class="min-h-screen w-screen flex flex-col">
  <header class="h-14 px-6 flex items-center justify-between shrink-0">
    <button
      type="button"
      onclick={() => router.navigate('/chat')}
      class="text-[15px] font-medium tracking-tight text-[#e8eaed] bg-transparent border-0 cursor-pointer"
    >
      Hina Notes
    </button>
    <button
      type="button"
      onclick={() => router.navigate('/views')}
      class="btn btn-xs btn-ghost rounded-full px-3 h-8 text-xs text-[#9aa0a6] hover:text-[#e8eaed]"
    >
      All views
    </button>
  </header>

  <main class="flex-1 flex items-center justify-center px-6 pb-16">
    <div class="w-full max-w-sm">
      <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">{heading}</h1>
      <p class="mt-2 text-sm text-[#9aa0a6] leading-relaxed">{subtitle}</p>
      {@render children()}
      <div class="mt-8 pt-6 border-t border-white/[0.07] flex items-center justify-between text-xs text-[#9aa0a6]">
        <span>{footerText}</span>
        <button
          type="button"
          onclick={() => router.navigate(footerLinkTo)}
          class="text-[#a8c7fa] hover:underline font-medium bg-transparent border-0 cursor-pointer p-0"
        >
          {footerLinkLabel}
        </button>
      </div>
    </div>
  </main>
</div>
