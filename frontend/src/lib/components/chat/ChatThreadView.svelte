<script lang="ts">
  import ChatComposer from '../ChatComposer.svelte'
  import type { Chat } from '../../api/chat'

  interface Props {
    chat: Chat
  }

  let { chat }: Props = $props()

  let draft = $state('')
</script>

<section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 pt-6 pb-36">
  <div class="max-w-3xl mx-auto space-y-8">
    <div class="glass-sheet rounded-2xl p-5 flex items-start gap-4">
      <div class="w-14 h-14 rounded-2xl overflow-hidden shrink-0">
        {@html chat.persona.avatar_svg}
      </div>
      <div class="min-w-0 flex-1 space-y-1">
        <div class="flex flex-wrap items-center gap-2">
          <h2 class="text-base font-medium text-[#e8eaed]">Chat with {chat.persona.name}</h2>
          <span class="text-xs text-[#a8c7fa]">{chat.persona.tagline}</span>
        </div>
        <p class="text-xs text-[#9aa0a6] leading-relaxed">
          Style: <span class="text-[#d2d6dc]">{chat.explanation_style}</span>
        </p>
      </div>
    </div>

    <div class="flex justify-end">
      <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[82%] text-[15px] leading-relaxed">
        {chat.topic}
      </div>
    </div>
  </div>
</section>

<ChatComposer bind:value={draft} placeholder={`Message ${chat.persona.name}...`} />
