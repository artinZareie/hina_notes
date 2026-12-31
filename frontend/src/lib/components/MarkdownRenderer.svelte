<script lang="ts">
  import 'katex/dist/katex.min.css'
  import { renderMarkdown } from '../markdown'

  interface Props {
    content: string
    streaming?: boolean
  }

  let { content, streaming = false }: Props = $props()

  let html = $derived(renderMarkdown(content))
</script>

<div class="text-[15px] break-words [&>*:first-child]:mt-0 [&>*:last-child]:mb-0">
  {@html html}{#if streaming}<span class="inline-block w-1.5 h-4 ml-1 align-middle bg-[#a8c7fa] animate-pulse"></span>{/if}
</div>
