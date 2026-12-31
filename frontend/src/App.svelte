<script lang="ts">
  import { onMount } from 'svelte'
  import { Router } from 'sv-router'
  import { ensureAuthReady } from './lib/router'
  import { auth } from './lib/stores/auth.svelte'

  onMount(() => {
    void ensureAuthReady()
  })
</script>

<div class="ambient-glow" aria-hidden="true"></div>

{#if auth.loading}
  <div class="h-screen w-screen flex items-center justify-center">
    <span class="loading loading-spinner loading-md text-[#a8c7fa]"></span>
  </div>
{:else}
  <Router />
{/if}
