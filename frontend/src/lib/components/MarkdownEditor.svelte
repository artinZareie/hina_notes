<script lang="ts">
  import MarkdownRenderer from './MarkdownRenderer.svelte'

  interface Props {
    value: string
    placeholder?: string
    disabled?: boolean
    rows?: number
    submitOnEnter?: boolean
    onSubmit?: () => void
  }

  let {
    value = $bindable(''),
    placeholder = 'Write a message...',
    disabled = false,
    rows = 2,
    submitOnEnter = false,
    onSubmit,
  }: Props = $props()

  let mode = $state<'write' | 'preview'>('write')
  let textareaEl = $state<HTMLTextAreaElement | null>(null)

  function applyWrap(prefix: string, suffix = prefix, fallback = 'text') {
    if (!textareaEl || disabled) return
    const start = textareaEl.selectionStart
    const end = textareaEl.selectionEnd
    const selected = value.slice(start, end) || fallback
    value = value.slice(0, start) + prefix + selected + suffix + value.slice(end)
    mode = 'write'
    requestAnimationFrame(() => {
      if (!textareaEl) return
      textareaEl.focus()
      textareaEl.setSelectionRange(start + prefix.length, start + prefix.length + selected.length)
    })
  }

  function applyLinePrefix(prefix: string) {
    if (!textareaEl || disabled) return
    const start = textareaEl.selectionStart
    const lineStart = value.lastIndexOf('\n', start - 1) + 1
    value = value.slice(0, lineStart) + prefix + value.slice(lineStart)
    mode = 'write'
    requestAnimationFrame(() => {
      if (!textareaEl) return
      textareaEl.focus()
      const pos = start + prefix.length
      textareaEl.setSelectionRange(pos, pos)
    })
  }

  function handleKeydown(event: KeyboardEvent) {
    if (submitOnEnter && event.key === 'Enter' && !event.shiftKey) {
      event.preventDefault()
      onSubmit?.()
    }
  }
</script>

<div class="space-y-2">
  <div class="flex items-center justify-between gap-2">
    <div class="flex items-center gap-0.5 flex-wrap">
      <button
        type="button"
        onclick={() => applyWrap('**', '**', 'bold')}
        disabled={disabled}
        title="Bold"
        aria-label="Bold"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-xs font-semibold text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        B
      </button>
      <button
        type="button"
        onclick={() => applyWrap('*', '*', 'italic')}
        disabled={disabled}
        title="Italic"
        aria-label="Italic"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-xs italic text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        I
      </button>
      <button
        type="button"
        onclick={() => applyWrap('`', '`', 'code')}
        disabled={disabled}
        title="Inline code"
        aria-label="Inline code"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-[11px] font-mono text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        &lt;/&gt;
      </button>
      <button
        type="button"
        onclick={() => applyLinePrefix('### ')}
        disabled={disabled}
        title="Heading"
        aria-label="Heading"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-xs font-medium text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        H
      </button>
      <button
        type="button"
        onclick={() => applyLinePrefix('- ')}
        disabled={disabled}
        title="Bullet list"
        aria-label="Bullet list"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-xs text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        List
      </button>
      <button
        type="button"
        onclick={() => applyLinePrefix('> ')}
        disabled={disabled}
        title="Quote"
        aria-label="Quote"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-xs text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        Quote
      </button>
      <button
        type="button"
        onclick={() => applyWrap('\(', '\)', 'x')}
        disabled={disabled}
        title="Math"
        aria-label="Math"
        class="btn btn-xs btn-ghost h-7 min-h-0 px-2 rounded-lg text-xs font-serif italic text-[#9aa0a6] hover:text-[#e8eaed]"
      >
        f(x)
      </button>
    </div>

    <div class="flex items-center rounded-full bg-white/[0.05] p-0.5 text-[11px]">
      <button
        type="button"
        onclick={() => (mode = 'write')}
        class={`px-2.5 py-0.5 rounded-full border-0 cursor-pointer transition-colors ${
          mode === 'write' ? 'bg-white/[0.12] text-[#e8eaed]' : 'bg-transparent text-[#9aa0a6]'
        }`}
      >
        Write
      </button>
      <button
        type="button"
        onclick={() => (mode = 'preview')}
        class={`px-2.5 py-0.5 rounded-full border-0 cursor-pointer transition-colors ${
          mode === 'preview' ? 'bg-white/[0.12] text-[#e8eaed]' : 'bg-transparent text-[#9aa0a6]'
        }`}
      >
        Preview
      </button>
    </div>
  </div>

  {#if mode === 'write'}
    <textarea
      bind:this={textareaEl}
      bind:value
      {rows}
      {placeholder}
      {disabled}
      onkeydown={handleKeydown}
      class="w-full bg-transparent text-sm text-[#e8eaed] placeholder-[#6e747c] leading-relaxed resize-none focus:outline-none"
    ></textarea>
  {:else}
    <div class="min-h-[3.5rem] max-h-52 overflow-y-auto quiet-scroll py-1">
      {#if value.trim()}
        <MarkdownRenderer content={value} />
      {:else}
        <p class="text-xs text-[#6e747c]">Nothing to preview yet.</p>
      {/if}
    </div>
  {/if}
</div>
