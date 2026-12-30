<script lang="ts">
  import { onMount } from 'svelte'
  import Sidebar from '../components/Sidebar.svelte'
  import Header from '../components/Header.svelte'
  import ChatComposer from '../components/ChatComposer.svelte'
  import { api, ApiError, type Chat, type Persona } from '../api'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  const stylePresets = [
    {
      label: 'Simple',
      prompt: 'Explain in plain, everyday language with zero unnecessary jargon.',
    },
    {
      label: 'Analogy',
      prompt: 'Explain using a vivid, memorable analogy from the real world.',
    },
    {
      label: 'Story',
      prompt: 'Turn the concept into a short narrative with characters and tension.',
    },
    {
      label: 'Step-by-step',
      prompt: 'Break it down into clear, numbered steps building from first principles.',
    },
    {
      label: 'Expert',
      prompt: 'Give a rigorous, technical explanation covering trade-offs and edge cases.',
    },
  ]

  let sidebarOpen = $state(true)
  let loading = $state(true)
  let loadError = $state('')

  let personas = $state<Persona[]>([])
  let chats = $state<Chat[]>([])
  let activeChatId = $state<number | null>(null)

  let topic = $state('')
  let title = $state('')
  let selectedPersonaId = $state<number | null>(null)
  let explanationStyle = $state(stylePresets[0].prompt)
  let creating = $state(false)
  let createError = $state('')

  let deletingId = $state<number | null>(null)
  let draft = $state('')

  let activeChat = $derived(chats.find((c) => c.id === activeChatId) ?? null)
  let selectedPersona = $derived(personas.find((p) => p.id === selectedPersonaId) ?? null)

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
      const [personasRes, chatsRes] = await Promise.all([api.listPersonas(), api.listChats()])
      personas = personasRes.personas
      chats = chatsRes.chats
      if (personas.length > 0 && selectedPersonaId === null) {
        selectedPersonaId = personas[0].id
      }
      if (chats.length > 0) {
        activeChatId = chats[0].id
      }
    } catch (err) {
      loadError = err instanceof ApiError ? err.message : 'Failed to load workspace'
    } finally {
      loading = false
    }
  })

  function startNewChat() {
    activeChatId = null
    createError = ''
  }

  async function handleCreateChat(event: SubmitEvent) {
    event.preventDefault()
    if (!selectedPersonaId) {
      createError = 'Please select a persona'
      return
    }
    createError = ''
    creating = true
    try {
      const res = await api.createChat({
        title: title.trim() || undefined,
        topic: topic.trim(),
        persona_id: selectedPersonaId,
        explanation_style: explanationStyle.trim(),
      })
      chats = [res.chat, ...chats]
      activeChatId = res.chat.id
      topic = ''
      title = ''
    } catch (err) {
      createError = err instanceof ApiError ? err.message : 'Unable to create chat'
    } finally {
      creating = false
    }
  }

  async function handleDeleteChat(id: number, event?: MouseEvent) {
    event?.stopPropagation()
    deletingId = id
    try {
      await api.deleteChat(id)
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
        onclick={startNewChat}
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
      <section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 pt-6 pb-36">
        <div class="max-w-3xl mx-auto space-y-8">
          <div class="glass-sheet rounded-2xl p-5 flex items-start gap-4">
            <div class="w-14 h-14 rounded-2xl overflow-hidden shrink-0">
              {@html activeChat.persona.avatar_svg}
            </div>
            <div class="min-w-0 flex-1 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-medium text-[#e8eaed]">{activeChat.persona.name}</h2>
                <span class="text-xs text-[#a8c7fa]">{activeChat.persona.tagline}</span>
              </div>
              <p class="text-xs text-[#9aa0a6] leading-relaxed">
                Style: <span class="text-[#d2d6dc]">{activeChat.explanation_style}</span>
              </p>
            </div>
          </div>

          <div class="flex justify-end">
            <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[82%] text-[15px] leading-relaxed">
              {activeChat.topic}
            </div>
          </div>

          <article class="space-y-3 text-[15px] leading-[1.7] text-[#d2d6dc]">
            <p>
              Chat saved with <strong class="font-medium text-[#e8eaed]">{activeChat.persona.name}</strong>.
              Message turns and live streaming will appear here once the messaging endpoint is connected.
            </p>
          </article>
        </div>
      </section>

      <ChatComposer bind:value={draft} placeholder={`Reply to ${activeChat.persona.name}...`} />
    {:else}
      <section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 py-8">
        <div class="max-w-3xl mx-auto space-y-8 pb-12">
          <div>
            <h1 class="text-2xl md:text-3xl font-medium tracking-tight text-[#e8eaed]">
              What's on your mind?
            </h1>
            <p class="mt-2 text-sm text-[#9aa0a6]">
              Set your anchor question, pick a persona from the catalog, and define how you want it explained.
            </p>
          </div>

          <form onsubmit={handleCreateChat} class="space-y-7">
            {#if createError}
              <div class="rounded-xl px-4 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
                {createError}
              </div>
            {/if}

            <div class="space-y-4">
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Anchor question or topic</span>
                <textarea
                  bind:value={topic}
                  rows="3"
                  required
                  disabled={creating}
                  placeholder="e.g. How does Raft consensus prevent split-brain during network partitions?"
                  class="textarea field-input w-full rounded-2xl px-4 py-3 text-sm leading-relaxed"
                ></textarea>
              </label>

              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Chat title (optional)</span>
                <input
                  type="text"
                  bind:value={title}
                  disabled={creating}
                  placeholder="Auto-generated from your topic if left blank"
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
            </div>

            <div class="space-y-3">
              <div class="flex items-center justify-between">
                <span class="text-xs font-medium text-[#9aa0a6]">Choose a persona</span>
                {#if selectedPersona}
                  <span class="text-xs text-[#a8c7fa]">{selectedPersona.name}</span>
                {/if}
              </div>

              {#if loading}
                <p class="text-xs text-[#9aa0a6]">Loading persona catalog...</p>
              {:else}
                <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                  {#each personas as persona (persona.id)}
                    <button
                      type="button"
                      onclick={() => (selectedPersonaId = persona.id)}
                      disabled={creating}
                      class={`text-left p-4 rounded-2xl border transition-all cursor-pointer flex flex-col gap-3 ${
                        selectedPersonaId === persona.id
                          ? 'bg-[#4c8df6]/15 border-[#a8c7fa]/50'
                          : 'glass-sheet border-white/[0.07] hover:border-white/[0.16]'
                      }`}
                    >
                      <div class="flex items-center gap-3">
                        <div class="w-12 h-12 rounded-xl overflow-hidden shrink-0">
                          {@html persona.avatar_svg}
                        </div>
                        <div class="min-w-0">
                          <p class="text-sm font-medium text-[#e8eaed] truncate">{persona.name}</p>
                          <p class="text-[11px] text-[#a8c7fa] truncate">{persona.tagline}</p>
                        </div>
                      </div>
                      <p class="text-xs text-[#9aa0a6] leading-relaxed">{persona.description}</p>
                    </button>
                  {/each}
                </div>
              {/if}
            </div>

            <div class="space-y-3">
              <span class="block text-xs font-medium text-[#9aa0a6]">Explanation style</span>
              <div class="flex flex-wrap gap-2">
                {#each stylePresets as preset (preset.label)}
                  <button
                    type="button"
                    onclick={() => (explanationStyle = preset.prompt)}
                    disabled={creating}
                    class={`px-3.5 py-1.5 rounded-full text-xs border transition-colors cursor-pointer ${
                      explanationStyle === preset.prompt
                        ? 'bg-[#4c8df6]/20 border-[#a8c7fa]/50 text-[#a8c7fa]'
                        : 'bg-white/[0.04] border-white/[0.08] text-[#d2d6dc] hover:bg-white/[0.08]'
                    }`}
                  >
                    {preset.label}
                  </button>
                {/each}
              </div>

              <textarea
                bind:value={explanationStyle}
                rows="2"
                required
                disabled={creating}
                placeholder="Describe how you want this explained..."
                class="textarea field-input w-full rounded-2xl px-4 py-3 text-sm"
              ></textarea>
            </div>

            <div class="flex justify-end pt-1">
              <button
                type="submit"
                disabled={creating || !topic.trim() || !selectedPersonaId || !explanationStyle.trim()}
                class="btn btn-accent h-11 px-7 rounded-full text-sm font-medium"
              >
                {creating ? 'Creating chat...' : 'Start chat'}
              </button>
            </div>
          </form>
        </div>
      </section>
    {/if}
  </main>
</div>
