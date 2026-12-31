<script lang="ts">
  import { onMount } from 'svelte'
  import Sidebar from '../components/Sidebar.svelte'
  import Header from '../components/Header.svelte'
  import NewChatStudio from '../components/chat/NewChatStudio.svelte'
  import ChatThreadView from '../components/chat/ChatThreadView.svelte'
  import { chatApi, type Chat, type ExplanationStyle, type Persona } from '../api/chat'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  let sidebarOpen = $state(true)
  let loading = $state(true)
  let loadError = $state('')

  let personas = $state<Persona[]>([])
  let styles = $state<ExplanationStyle[]>([])
  let chats = $state<Chat[]>([])
  let activeChatId = $state<number | null>(null)
  let deletingId = $state<number | null>(null)

  let activeChat = $derived(chats.find((c) => c.id === activeChatId) ?? null)

  let initials = $derived.by(() => {
    const name = auth.user?.name?.trim()
    if (!name) return 'HN'
    return name
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase() ?? '')
      .join('')
  })

  onMount(async () => {
    loading = true
    loadError = ''
    try {
      const [personasRes, stylesRes, chatsRes] = await Promise.all([
        chatApi.listPersonas(),
        chatApi.listExplanationStyles(),
        chatApi.listChats(),
      ])
      personas = personasRes.personas
      styles = stylesRes.styles
      chats = chatsRes.chats
      if (chats.length > 0) {
        activeChatId = chats[0].id
      }
    } catch (err) {
      loadError = err instanceof ApiError ? err.message : 'Failed to load workspace'
    } finally {
      loading = false
    }
  })

  function handleCreated(chat: Chat) {
    chats = [chat, ...chats]
    activeChatId = chat.id
  }

  async function handleDeleteChat(id: number, event?: MouseEvent) {
    event?.stopPropagation()
    deletingId = id
    try {
      await chatApi.deleteChat(id)
      chats = chats.filter((c) => c.id !== id)
      if (activeChatId === id) {
        activeChatId = chats.length > 0 ? chats[0].id : null
      }
    } catch (err) {
      loadError = err instanceof ApiError ? err.message : 'Failed to delete chat'
    } finally {
      deletingId = null
    }
  }

  async function handleLogout() {
    await auth.logout()
    router.navigate('/login')
  }
</script>

<div class="flex h-screen w-screen overflow-hidden">
  <Sidebar open={sidebarOpen} onToggle={() => (sidebarOpen = !sidebarOpen)}>
    <div class="px-2.5 pb-3 space-y-0.5 shrink-0">
      <button
        type="button"
        onclick={() => (activeChatId = null)}
        class={`w-full flex items-center gap-3 px-3 py-2 rounded-full text-[13px] font-medium border-0 cursor-pointer text-left ${
          activeChatId === null ? 'nav-item-active' : 'nav-item bg-transparent'
        }`}
      >
        <svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M12 20h9"></path>
          <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"></path>
        </svg>
        <span class="truncate">New chat</span>
      </button>
    </div>

    <nav class="flex-1 overflow-y-auto quiet-scroll px-2.5 py-2 space-y-0.5">
      <p class="px-3 pt-2 pb-1.5 text-[11px] font-medium text-[#6e747c]">Recent</p>
      {#if loading}
        <p class="px-3 py-2 text-xs text-[#6e747c]">Loading chats...</p>
      {:else if chats.length === 0}
        <p class="px-3 py-2 text-xs text-[#6e747c]">No chats yet</p>
      {:else}
        {#each chats as chat (chat.id)}
          <div
            class={`group flex items-center gap-2 px-2.5 py-1.5 rounded-full transition-colors ${
              chat.id === activeChatId ? 'nav-item-active font-medium' : 'nav-item'
            }`}
          >
            <button
              type="button"
              onclick={() => (activeChatId = chat.id)}
              class="flex items-center gap-2.5 min-w-0 flex-1 bg-transparent border-0 cursor-pointer text-left p-0 text-inherit"
            >
              <span class="w-5 h-5 rounded-full overflow-hidden shrink-0 block">
                {@html chat.persona.avatar_svg}
              </span>
              <span class="text-[13px] truncate">{chat.title}</span>
            </button>
            <button
              type="button"
              onclick={(e) => handleDeleteChat(chat.id, e)}
              disabled={deletingId === chat.id}
              class="opacity-0 group-hover:opacity-100 btn btn-xs btn-ghost btn-circle text-[#9aa0a6] hover:text-[#f28b82] shrink-0 transition-opacity"
              aria-label="Delete chat"
            >
              <svg class="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
              </svg>
            </button>
          </div>
        {/each}
      {/if}
    </nav>

    {#snippet footer()}
      <div class="p-2.5">
        <div class="flex items-center justify-between gap-1 px-2 py-1.5 rounded-full hover:bg-white/[0.05] transition-colors">
          <button
            type="button"
            onclick={() => router.navigate('/account')}
            class="flex items-center gap-2.5 min-w-0 flex-1 bg-transparent border-0 cursor-pointer text-left p-0"
          >
            <div class="w-7 h-7 rounded-full bg-[#30333a] text-[#e8eaed] flex items-center justify-center text-[11px] font-medium shrink-0">
              {initials}
            </div>
            <div class="min-w-0">
              <p class="text-[13px] font-medium text-[#e8eaed] truncate leading-tight">
                {auth.user?.name ?? 'User'}
              </p>
              <p class="text-[11px] text-[#9aa0a6] truncate leading-tight">
                {auth.user?.email ?? 'Account'}
              </p>
            </div>
          </button>
          <button
            type="button"
            onclick={() => router.navigate('/account')}
            class="btn btn-xs btn-ghost btn-circle text-[#9aa0a6] hover:text-[#e8eaed]"
            aria-label="Settings"
          >
            <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
              <circle cx="12" cy="12" r="3"></circle>
              <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 1 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 1 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 1 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 1 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
            </svg>
          </button>
        </div>
      </div>
    {/snippet}
  </Sidebar>

  <main class="flex-1 flex flex-col h-full min-w-0 relative">
    <Header
      title={activeChat ? activeChat.title : 'New chat'}
      showSidebarToggle={!sidebarOpen}
      onToggleSidebar={() => (sidebarOpen = !sidebarOpen)}
    >
      {#snippet actions()}
        {#if activeChat}
          <button
            type="button"
            onclick={() => handleDeleteChat(activeChat.id)}
            disabled={deletingId === activeChat.id}
            class="btn btn-xs btn-ghost rounded-full px-3 h-8 text-xs text-[#f28b82] hover:bg-[#f28b82]/10"
          >
            Delete
          </button>
        {/if}
        <button
          type="button"
          onclick={() => router.navigate('/account')}
          class="btn btn-xs btn-ghost rounded-full px-3 h-8 text-xs text-[#9aa0a6] hover:text-[#e8eaed] hover:bg-white/[0.06]"
        >
          Account
        </button>
        <button
          type="button"
          onclick={handleLogout}
          class="btn btn-xs btn-ghost rounded-full px-3 h-8 text-xs text-[#9aa0a6] hover:text-[#e8eaed] hover:bg-white/[0.06]"
        >
          Log out
        </button>
      {/snippet}
    </Header>

    {#if loadError}
      <div class="px-6 pt-2">
        <div class="max-w-3xl mx-auto rounded-xl px-4 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
          {loadError}
        </div>
      </div>
    {/if}

    {#if activeChat}
      <ChatThreadView chat={activeChat} />
    {:else}
      <NewChatStudio {personas} {styles} loadingPersonas={loading} onCreated={handleCreated} />
    {/if}
  </main>
</div>
