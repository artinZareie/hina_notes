<script lang="ts">
  interface Props {
    value?: string
    placeholder?: string
    onSend?: (text: string) => void
  }

  let { value = $bindable(''), placeholder = 'Message Hina Notes', onSend }: Props = $props()

  function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    const trimmed = value.trim()
    if (!trimmed) return
    onSend?.(trimmed)
    value = ''
  }
</script>

<footer class="pointer-events-none absolute inset-x-0 bottom-0 px-4 md:px-8 pb-5 pt-10 bg-gradient-to-t from-[#131314] via-[#131314]/85 to-transparent">
  <form onsubmit={handleSubmit} class="pointer-events-auto max-w-3xl mx-auto glass-composer rounded-[1.75rem] px-4 py-3">
    <input
      type="text"
      bind:value
      {placeholder}
      class="w-full bg-transparent border-0 focus:outline-none text-[15px] text-[#e8eaed] placeholder:text-[#9aa0a6] px-1 pb-2.5"
    />
    <div class="flex items-center justify-between pt-1">
      <button
        type="button"
        class="btn btn-sm btn-ghost btn-circle text-[#9aa0a6] hover:text-[#e8eaed] hover:bg-white/[0.08]"
        aria-label="Add attachment"
      >
        <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
          <line x1="12" y1="5" x2="12" y2="19"></line>
          <line x1="5" y1="12" x2="19" y2="12"></line>
        </svg>
      </button>
      <button type="submit" class="btn btn-sm btn-circle btn-accent" aria-label="Send message">
        <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round">
          <line x1="12" y1="19" x2="12" y2="5"></line>
          <polyline points="5 12 12 5 19 12"></polyline>
        </svg>
      </button>
    </div>
  </form>
</footer>
