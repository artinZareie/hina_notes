<script lang="ts">
  import ChatComposer from '../ChatComposer.svelte'
  import { chatApi, type Chat, type ChatMessage } from '../../api/chat'
  import { ApiError } from '../../api/client'

  interface Props {
    chat: Chat
  }

  interface BranchNode {
    message: ChatMessage
    siblingIndex: number
    siblingCount: number
    siblings: ChatMessage[]
    parentKey: string
  }

  let { chat }: Props = $props()

  let messages = $state<ChatMessage[]>([])
  let selectedBranch = $state<Record<string, number>>({})
  let loading = $state(false)
  let streaming = $state(false)
  let streamingContent = $state('')
  let error = $state('')
  let draft = $state('')

  let editingMessageId = $state<number | null>(null)
  let editDraft = $state('')

  function toParentKey(parentId: number | null): string {
    return parentId === null ? 'root' : String(parentId)
  }

  let activePath = $derived.by<BranchNode[]>(() => {
    const byParent = new Map<string, ChatMessage[]>()
    for (const msg of messages) {
      const key = toParentKey(msg.parent_id)
      const list = byParent.get(key)
      if (list) {
        list.push(msg)
      } else {
        byParent.set(key, [msg])
      }
    }

    const path: BranchNode[] = []
    let parentKey = 'root'
    const visited = new Set<number>()

    while (true) {
      const siblings = byParent.get(parentKey)
      if (!siblings || siblings.length === 0) break

      const preferredId = selectedBranch[parentKey]
      let idx = preferredId !== undefined ? siblings.findIndex((s) => s.id === preferredId) : -1
      if (idx === -1) {
        idx = siblings.length - 1
      }

      const chosen = siblings[idx]
      if (visited.has(chosen.id)) break
      visited.add(chosen.id)

      path.push({
        message: chosen,
        siblingIndex: idx,
        siblingCount: siblings.length,
        siblings,
        parentKey,
      })

      parentKey = String(chosen.id)
    }

    return path
  })

  $effect(() => {
    const id = chat.id
    loading = true
    error = ''
    streamingContent = ''
    selectedBranch = {}
    editingMessageId = null
    editDraft = ''
    chatApi
      .listMessages(id)
      .then((res) => {
        if (chat.id === id) {
          messages = res.messages
        }
      })
      .catch((err) => {
        if (chat.id === id) {
          error = err instanceof ApiError ? err.message : 'Failed to load messages'
        }
      })
      .finally(() => {
        if (chat.id === id) {
          loading = false
        }
      })
  })

  function selectSibling(node: BranchNode, nextIndex: number) {
    if (nextIndex < 0 || nextIndex >= node.siblingCount) return
    const target = node.siblings[nextIndex]
    selectedBranch = {
      ...selectedBranch,
      [node.parentKey]: target.id,
    }
    editingMessageId = null
  }

  function startEdit(msg: ChatMessage) {
    if (streaming) return
    editingMessageId = msg.id
    editDraft = msg.content
  }

  function cancelEdit() {
    editingMessageId = null
    editDraft = ''
  }

  async function sendWithParent(text: string, parentId: number | null) {
    const trimmed = text.trim()
    if (!trimmed || streaming) return

    error = ''
    streaming = true
    streamingContent = ''
    editingMessageId = null
    editDraft = ''

    const tempUserId = -Date.now()
    const parentKey = toParentKey(parentId)
    messages = [
      ...messages,
      {
        id: tempUserId,
        chat_id: chat.id,
        parent_id: parentId,
        role: 'user',
        content: trimmed,
        created_at: new Date().toISOString(),
      },
    ]
    selectedBranch = {
      ...selectedBranch,
      [parentKey]: tempUserId,
    }

    try {
      await chatApi.streamMessage(chat.id, trimmed, parentId, {
        onDelta(delta) {
          streamingContent += delta
        },
        onDone(payload) {
          messages = [
            ...messages.filter((m) => m.id !== tempUserId),
            payload.user_message,
            payload.assistant_message,
          ]
          selectedBranch = {
            ...selectedBranch,
            [parentKey]: payload.user_message.id,
            [String(payload.user_message.id)]: payload.assistant_message.id,
          }
          streamingContent = ''
        },
      })
    } catch (err) {
      messages = messages.filter((m) => m.id !== tempUserId)
      error = err instanceof ApiError ? err.message : 'Failed to stream response'
      streamingContent = ''
    } finally {
      streaming = false
    }
  }

  function handleSend(text: string) {
    const lastNode = activePath.length > 0 ? activePath[activePath.length - 1] : null
    const parentId = lastNode ? lastNode.message.id : null
    sendWithParent(text, parentId)
  }

  function handleEditSubmit(msg: ChatMessage, event: SubmitEvent) {
    event.preventDefault()
    sendWithParent(editDraft, msg.parent_id)
  }
</script>

<section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 pt-6 pb-36">
  <div class="max-w-3xl mx-auto space-y-8">
    <header class="pb-6 border-b border-white/[0.06] flex items-center gap-4">
      <div class="w-11 h-11 rounded-full overflow-hidden shrink-0 ring-1 ring-white/10">
        {@html chat.persona.avatar_svg}
      </div>
      <div class="min-w-0 flex-1 space-y-0.5">
        <div class="flex flex-wrap items-baseline gap-x-2.5 gap-y-0.5">
          <h2 class="text-base font-medium text-[#e8eaed] tracking-tight">
            Chat with {chat.persona.name}
          </h2>
          <span class="text-xs text-[#a8c7fa]/85">{chat.persona.tagline}</span>
        </div>
        <p class="text-xs text-[#9aa0a6] leading-relaxed">
          {chat.explanation_style}
        </p>
      </div>
    </header>

    <div class="flex justify-end">
      <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[82%] text-[15px] leading-relaxed">
        {chat.topic}
      </div>
    </div>

    {#if error}
      <p class="text-xs text-[#f28b82]">{error}</p>
    {/if}

    {#if loading}
      <p class="text-xs text-[#9aa0a6]">Loading messages...</p>
    {:else}
      {#each activePath as node (node.message.id)}
        {#if node.message.role === 'user'}
          <div class="flex flex-col items-end gap-1.5 group">
            {#if editingMessageId === node.message.id}
              <form
                onsubmit={(e) => handleEditSubmit(node.message, e)}
                class="w-full max-w-[86%] rounded-3xl bg-white/[0.04] p-4 space-y-3"
              >
                <textarea
                  bind:value={editDraft}
                  rows="3"
                  required
                  disabled={streaming}
                  class="w-full bg-transparent text-sm text-[#e8eaed] leading-relaxed resize-none focus:outline-none"
                ></textarea>
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    onclick={cancelEdit}
                    disabled={streaming}
                    class="btn btn-xs btn-ghost rounded-full h-8 px-3.5 text-xs text-[#9aa0a6] hover:text-[#e8eaed]"
                  >
                    Cancel
                  </button>
                  <button
                    type="submit"
                    disabled={streaming || !editDraft.trim()}
                    class="btn btn-xs btn-accent rounded-full h-8 px-4 text-xs font-medium"
                  >
                    Save &amp; submit
                  </button>
                </div>
              </form>
            {:else}
              <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[82%] text-[15px] leading-relaxed whitespace-pre-wrap">
                {node.message.content}
              </div>
              <div class="flex items-center gap-2 px-1 text-[11px] text-[#9aa0a6]">
                {#if node.siblingCount > 1}
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      onclick={() => selectSibling(node, node.siblingIndex - 1)}
                      disabled={node.siblingIndex === 0 || streaming}
                      class="btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed]"
                      aria-label="Previous branch"
                    >
                      <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <polyline points="15 18 9 12 15 6"></polyline>
                      </svg>
                    </button>
                    <span class="font-mono text-[11px] text-[#d2d6dc]">
                      {node.siblingIndex + 1} / {node.siblingCount}
                    </span>
                    <button
                      type="button"
                      onclick={() => selectSibling(node, node.siblingIndex + 1)}
                      disabled={node.siblingIndex === node.siblingCount - 1 || streaming}
                      class="btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed]"
                      aria-label="Next branch"
                    >
                      <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <polyline points="9 18 15 12 9 6"></polyline>
                      </svg>
                    </button>
                  </div>
                {/if}
                <button
                  type="button"
                  onclick={() => startEdit(node.message)}
                  disabled={streaming}
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 btn btn-xs btn-ghost rounded-full h-6 min-h-0 px-2 text-[11px] text-[#9aa0a6] hover:text-[#e8eaed] transition-opacity"
                >
                  Edit
                </button>
              </div>
            {/if}
          </div>
        {:else}
          <article class="text-[15px] leading-[1.7] text-[#e8eaed] whitespace-pre-wrap">
            {node.message.content}
          </article>
        {/if}
      {/each}

      {#if streaming}
        <article class="text-[15px] leading-[1.7] text-[#e8eaed] whitespace-pre-wrap">
          {streamingContent}<span class="inline-block w-1.5 h-4 ml-0.5 align-middle bg-[#a8c7fa] animate-pulse"></span>
        </article>
      {/if}
    {/if}
  </div>
</section>

<ChatComposer bind:value={draft} placeholder={`Message ${chat.persona.name}...`} onSend={handleSend} />
