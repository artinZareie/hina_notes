<script lang="ts">
  import MarkdownEditor from './MarkdownEditor.svelte'

  interface Props {
    value?: string
    placeholder?: string
    disabled?: boolean
    onSend?: (text: string) => void
  }

  let {
    value = $bindable(''),
    placeholder = 'Ask anything...',
    disabled = false,
    onSend,
  }: Props = $props()

  function submit() {
    const trimmed = value.trim()
    if (!trimmed || disabled) return
    onSend?.(trimmed)
    value = ''
  }

  function handleFormSubmit(event: SubmitEvent) {
    event.preventDefault()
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
      {disabled}
      rows={2}
      submitOnEnter={true}
      onSubmit={submit}
    />

    <div class="flex items-center justify-between pt-1">
      <span class="text-[11px] text-[#6e747c]">Enter to send · Shift+Enter for newline</span>
      <button
        type="submit"
        disabled={disabled || !value.trim()}
        class="btn btn-sm btn-accent rounded-full h-8 min-h-0 px-4 text-xs font-medium"
      >
        Send
      </button>
    </div>
  </form>
</div>
