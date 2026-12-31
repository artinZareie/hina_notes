<script lang="ts">
  import MarkdownEditor from './MarkdownEditor.svelte'

  interface Props {
    value?: string
    placeholder?: string
    disabled?: boolean
    streaming?: boolean
    onSend?: (text: string) => void
    onStop?: () => void
  }

  let {
    value = $bindable(''),
    placeholder = 'Ask anything...',
    disabled = false,
    streaming = false,
    onSend,
    onStop,
  }: Props = $props()

  function submit() {
    const trimmed = value.trim()
    if (!trimmed || disabled || streaming) return
    onSend?.(trimmed)
    value = ''
  }

  function handleFormSubmit(event: SubmitEvent) {
    event.preventDefault()
    if (streaming) {
      onStop?.()
      return
    }
    submit()
  }
</script>

<div class="pointer-events-none absolute inset-x-0 bottom-0 px-4 md:px-8 pb-5 pt-10 bg-gradient-to-t from-[#131417] via-[#131417]/90 to-transparent">
  <form
    onsubmit={handleFormSubmit}
    class="pointer-events-auto max-w-3xl mx-auto rounded-3xl bg-[#1e2026]/95 backdrop-blur-xl px-4 py-3 shadow-2xl space-y-2"
  >
    <MarkdownEditor
      bind:value
      {placeholder}
      disabled={disabled || streaming}
      rows={2}
      submitOnEnter={true}
      onSubmit={submit}
    />

    <div class="flex items-center justify-between pt-1">
      <span class="text-[11px] text-[#6e747c]">
        {streaming ? 'Generating response...' : 'Enter to send · Shift+Enter for newline'}
      </span>
      {#if streaming}
        <button
          type="button"
          onclick={() => onStop?.()}
          class="btn btn-sm btn-danger-subtle rounded-full h-8 min-h-0 px-4 text-xs font-medium flex items-center gap-1.5"
        >
          <svg class="w-3 h-3" viewBox="0 0 24 24" fill="currentColor">
            <rect x="6" y="6" width="12" height="12" rx="2"></rect>
          </svg>
          <span>Stop</span>
        </button>
      {:else}
        <button
          type="submit"
          disabled={disabled || !value.trim()}
          class="btn btn-sm btn-accent rounded-full h-8 min-h-0 px-4 text-xs font-medium"
        >
          Send
        </button>
      {/if}
    </div>
  </form>
</div>
