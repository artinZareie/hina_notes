<script lang="ts">
  import ChatComposer from '../ChatComposer.svelte'
  import MarkdownRenderer from '../MarkdownRenderer.svelte'
  import MarkdownEditor from '../MarkdownEditor.svelte'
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
  let regeneratingForUserMsgId = $state<number | null>(null)
  let continuingMessageId = $state<number | null>(null)
  let abortController: AbortController | null = null
  const autoStartedChatIds = new Set<number>()
  let error = $state('')
  let draft = $state('')

  let editingMessageId = $state<number | null>(null)
  let editDraft = $state('')
  let copiedMessageId = $state<number | null>(null)
  let copyTimer: ReturnType<typeof setTimeout> | null = null

  function toParentKey(parentId: number | null): string {
    return parentId === null ? 'root' : String(parentId)
  }

  function isAbortError(err: unknown): boolean {
    return err instanceof DOMException && err.name === 'AbortError'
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
    abortController?.abort()
    abortController = null
    loading = true
    streaming = false
    error = ''
    streamingContent = ''
    regeneratingForUserMsgId = null
    continuingMessageId = null
    selectedBranch = {}
    editingMessageId = null
    editDraft = ''
    chatApi
      .listMessages(id)
      .then((res) => {
        if (chat.id === id) {
          messages = res.messages
          if (res.messages.length === 0 && chat.topic.trim() && !autoStartedChatIds.has(id)) {
            autoStartedChatIds.add(id)
            queueMicrotask(() => {
              if (chat.id === id) {
                sendWithParent(chat.topic, null)
              }
            })
          }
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

    return () => {
      if (copyTimer) {
        clearTimeout(copyTimer)
        copyTimer = null
      }
    }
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

  function handleStop() {
    abortController?.abort()
  }

  async function syncMessagesAfterAbort(chatId: number, expectedText: string) {
    const wait = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))
    const snippet = expectedText.trim().slice(-24)

    for (const delay of [150, 300]) {
      await wait(delay)
      if (chat.id !== chatId) return
      try {
        const res = await chatApi.listMessages(chatId)
        if (chat.id !== chatId) return
        messages = res.messages
        if (!snippet || res.messages.some((m) => m.role === 'assistant' && m.content.includes(snippet))) {
          return
        }
      } catch {
        return
      }
    }
  }

  async function handleCopy(msgId: number, text: string) {
    try {
      await navigator.clipboard.writeText(text)
      copiedMessageId = msgId
      if (copyTimer) clearTimeout(copyTimer)
      copyTimer = setTimeout(() => {
        if (copiedMessageId === msgId) {
          copiedMessageId = null
        }
      }, 1500)
    } catch {
      error = 'Failed to copy to clipboard'
    }
  }

  async function sendWithParent(text: string, parentId: number | null) {
    const trimmed = text.trim()
    if (!trimmed || streaming) return

    const controller = new AbortController()
    abortController = controller
    error = ''
    streaming = true
    streamingContent = ''
    regeneratingForUserMsgId = null
    continuingMessageId = null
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
        signal: controller.signal,
        onDelta(delta) {
          streamingContent += delta
        },
        onDone(payload) {
          if (payload.user_message) {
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
          }
          streamingContent = ''
        },
      })
    } catch (err) {
      if (isAbortError(err)) {
        const partial = streamingContent
        streamingContent = ''
        await syncMessagesAfterAbort(chat.id, partial)
      } else {
        messages = messages.filter((m) => m.id !== tempUserId)
        error = err instanceof ApiError ? err.message : 'Failed to stream response'
        streamingContent = ''
      }
    } finally {
      streaming = false
      abortController = null
    }
  }

  async function handleRegenerate(assistantMsg: ChatMessage, differentAngle = false) {
    if (streaming || assistantMsg.parent_id === null) return
    const userMsgId = assistantMsg.parent_id
    const controller = new AbortController()
    abortController = controller
    error = ''
    streaming = true
    streamingContent = ''
    regeneratingForUserMsgId = userMsgId
    continuingMessageId = null

    try {
      await chatApi.regenerateMessage(chat.id, userMsgId, differentAngle, {
        signal: controller.signal,
        onDelta(delta) {
          streamingContent += delta
        },
        onDone(payload) {
          messages = [...messages, payload.assistant_message]
          selectedBranch = {
            ...selectedBranch,
            [String(userMsgId)]: payload.assistant_message.id,
          }
          streamingContent = ''
        },
      })
    } catch (err) {
      if (isAbortError(err)) {
        const partial = streamingContent
        streamingContent = ''
        await syncMessagesAfterAbort(chat.id, partial)
      } else {
        error = err instanceof ApiError ? err.message : 'Failed to regenerate response'
        streamingContent = ''
      }
    } finally {
      streaming = false
      regeneratingForUserMsgId = null
      abortController = null
    }
  }

  async function handleContinue(assistantMsg: ChatMessage) {
    if (streaming) return
    const controller = new AbortController()
    abortController = controller
    error = ''
    streaming = true
    streamingContent = ''
    regeneratingForUserMsgId = null
    continuingMessageId = assistantMsg.id

    try {
      await chatApi.continueMessage(chat.id, assistantMsg.id, {
        signal: controller.signal,
        onDelta(delta) {
          streamingContent += delta
        },
        onDone(payload) {
          messages = messages.map((m) =>
            m.id === payload.assistant_message.id ? payload.assistant_message : m,
          )
          streamingContent = ''
        },
      })
    } catch (err) {
      if (isAbortError(err)) {
        const partial = streamingContent
        streamingContent = ''
        await syncMessagesAfterAbort(chat.id, partial)
      } else {
        error = err instanceof ApiError ? err.message : 'Failed to continue response'
        streamingContent = ''
      }
    } finally {
      streaming = false
      continuingMessageId = null
      abortController = null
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

<section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 pt-6 pb-48">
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

    {#if !loading && activePath.length > 0 && activePath[0].message.content.trim() !== chat.topic.trim()}
      <div class="flex justify-end">
        <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[82%] text-[15px] leading-relaxed">
          <MarkdownRenderer content={chat.topic} />
        </div>
      </div>
    {/if}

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
                <MarkdownEditor bind:value={editDraft} rows={3} disabled={streaming} />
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
              <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[82%] text-[15px] leading-relaxed">
                <MarkdownRenderer content={node.message.content} />
              </div>
              <div class="flex items-center gap-1.5 px-1 text-[11px] text-[#9aa0a6]">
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
                  onclick={() => handleCopy(node.message.id, node.message.content)}
                  title={copiedMessageId === node.message.id ? 'Copied' : 'Copy message'}
                  aria-label="Copy message"
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed] transition-opacity"
                >
                  {#if copiedMessageId === node.message.id}
                    <svg class="w-3.5 h-3.5 text-[#81c995]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <polyline points="20 6 9 17 4 12"></polyline>
                    </svg>
                  {:else}
                    <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                      <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                    </svg>
                  {/if}
                </button>
                <button
                  type="button"
                  onclick={() => startEdit(node.message)}
                  disabled={streaming}
                  title="Edit message"
                  aria-label="Edit message"
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed] transition-opacity"
                >
                  <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <path d="M12 20h9"></path>
                    <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"></path>
                  </svg>
                </button>
              </div>
            {/if}
          </div>
        {:else}
          <div class="space-y-2 group">
            {#if streaming && regeneratingForUserMsgId !== null && node.message.parent_id === regeneratingForUserMsgId}
              <MarkdownRenderer content={streamingContent} streaming={true} />
            {:else if streaming && continuingMessageId === node.message.id}
              <MarkdownRenderer content={node.message.content + streamingContent} streaming={true} />
            {:else}
              <MarkdownRenderer content={node.message.content} />
              <div class="flex items-center gap-1.5 text-[11px] text-[#9aa0a6]">
                {#if node.siblingCount > 1}
                  <div class="flex items-center gap-1">
                    <button
                      type="button"
                      onclick={() => selectSibling(node, node.siblingIndex - 1)}
                      disabled={node.siblingIndex === 0 || streaming}
                      class="btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed]"
                      aria-label="Previous response"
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
                      aria-label="Next response"
                    >
                      <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                        <polyline points="9 18 15 12 9 6"></polyline>
                      </svg>
                    </button>
                  </div>
                {/if}
                <button
                  type="button"
                  onclick={() => handleCopy(node.message.id, node.message.content)}
                  title={copiedMessageId === node.message.id ? 'Copied' : 'Copy response'}
                  aria-label="Copy response"
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed] transition-opacity"
                >
                  {#if copiedMessageId === node.message.id}
                    <svg class="w-3.5 h-3.5 text-[#81c995]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
                      <polyline points="20 6 9 17 4 12"></polyline>
                    </svg>
                  {:else}
                    <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                      <rect x="9" y="9" width="13" height="13" rx="2" ry="2"></rect>
                      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"></path>
                    </svg>
                  {/if}
                </button>
                <button
                  type="button"
                  onclick={() => handleRegenerate(node.message, false)}
                  disabled={streaming}
                  title="Regenerate response"
                  aria-label="Regenerate response"
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed] transition-opacity"
                >
                  <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <polyline points="23 4 23 10 17 10"></polyline>
                    <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10"></path>
                  </svg>
                </button>
                <button
                  type="button"
                  onclick={() => handleContinue(node.message)}
                  disabled={streaming}
                  title="Continue generation"
                  aria-label="Continue generation"
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 btn btn-xs btn-ghost btn-circle h-6 w-6 min-h-0 text-[#9aa0a6] hover:text-[#e8eaed] transition-opacity"
                >
                  <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                    <polygon points="5 4 15 12 5 20 5 4"></polygon>
                    <line x1="19" y1="5" x2="19" y2="19"></line>
                  </svg>
                </button>
              </div>
            {/if}
          </div>
        {/if}
      {/each}

      {#if streaming && regeneratingForUserMsgId === null && continuingMessageId === null}
        <MarkdownRenderer content={streamingContent} streaming={true} />
      {/if}
    {/if}
  </div>
</section>

<ChatComposer
  bind:value={draft}
  disabled={streaming}
  {streaming}
  placeholder={`Message ${chat.persona.name}...`}
  onSend={handleSend}
  onStop={handleStop}
/>
