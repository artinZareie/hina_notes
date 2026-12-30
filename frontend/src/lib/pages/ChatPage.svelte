<script lang="ts">
  import Sidebar from '../components/Sidebar.svelte'
  import Header from '../components/Header.svelte'
  import ChatComposer from '../components/ChatComposer.svelte'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  interface Thread {
    id: string
    title: string
  }

  interface Message {
    id: number
    role: 'user' | 'assistant'
    text: string
    bullets?: { label: string; detail: string }[]
  }

  const threads: Thread[] = [
    { id: '1', title: 'Liquid Glass UI' },
    { id: '2', title: 'Svelte 5 Migration' },
    { id: '3', title: 'Go Auth & TOTP Flow' },
    { id: '4', title: 'Email Verification Tokens' },
    { id: '5', title: 'CSRF Middleware Notes' },
    { id: '6', title: 'Release v1.0.0 Checklist' },
  ]

  let sidebarOpen = $state(true)
  let activeThreadId = $state('1')
  let draft = $state('')

  let messages = $state<Message[]>([
    {
      id: 1,
      role: 'user',
      text: 'Can we keep the chat workspace completely open, like Gemini, without heavy borders or neon gradients?',
    },
    {
      id: 2,
      role: 'assistant',
      text: 'Yes. Elevation comes from subtle tonal steps between the #1a1b1e sidebar and the #131314 canvas, rather than borders or glowing outlines.',
      bullets: [
        {
          label: 'Borderless reading stream:',
          detail: 'Incoming responses sit directly on the open canvas with comfortable line height and a centered reading measure.',
        },
        {
          label: 'Restrained liquid glass:',
          detail: 'Translucent blur and specular top rims are reserved for floating controls like the composer below.',
        },
        {
          label: 'Collapsible rail:',
          detail: 'Toggle the sidebar at any time for full-width focus, driven directly by Svelte 5 $state.',
        },
      ],
    },
  ])

  let activeThread = $derived(threads.find((t) => t.id === activeThreadId) ?? threads[0])

  let initials = $derived.by(() => {
    const name = auth.user?.name?.trim()
    if (!name) return 'HN'
    return name
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase() ?? '')
      .join('')
  })

  function handleSend(text: string) {
    messages.push({
      id: Date.now(),
      role: 'user',
      text,
    })
  }

  async function handleLogout() {
    await auth.logout()
    router.navigate('/login')
  }
</script>

<div class="flex h-screen w-screen overflow-hidden">
  <Sidebar open={sidebarOpen} onToggle={() => (sidebarOpen = !sidebarOpen)}>
    {#snippet headerActions()}
      <button
        type="button"
        class="btn btn-xs btn-ghost btn-circle text-[#9aa0a6] hover:text-[#e8eaed] hover:bg-white/[0.06]"
        aria-label="Search"
      >
        <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <circle cx="11" cy="11" r="7"></circle>
          <line x1="20" y1="20" x2="16.2" y2="16.2"></line>
        </svg>
      </button>
    {/snippet}

    <div class="px-2.5 pb-3 space-y-0.5 shrink-0">
      <button
        type="button"
        onclick={() => (messages = [])}
        class="nav-item w-full flex items-center gap-3 px-3 py-2 rounded-full text-[13px] font-medium bg-transparent border-0 cursor-pointer text-left"
      >
        <svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <path d="M12 20h9"></path>
          <path d="M16.5 3.5a2.121 2.121 0 0 1 3 3L7 19l-4 1 1-4L16.5 3.5z"></path>
        </svg>
        <span class="truncate">New chat</span>
      </button>
      <button
        type="button"
        onclick={() => router.navigate('/views')}
        class="nav-item w-full flex items-center gap-3 px-3 py-2 rounded-full text-[13px] font-medium bg-transparent border-0 cursor-pointer text-left"
      >
        <svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <rect x="3" y="3" width="7" height="7" rx="1"></rect>
          <rect x="14" y="3" width="7" height="7" rx="1"></rect>
          <rect x="3" y="14" width="7" height="7" rx="1"></rect>
          <rect x="14" y="14" width="7" height="7" rx="1"></rect>
        </svg>
        <span class="truncate">All views</span>
      </button>
    </div>

    <nav class="flex-1 overflow-y-auto quiet-scroll px-2.5 py-2 space-y-0.5">
      <p class="px-3 pt-2 pb-1.5 text-[11px] font-medium text-[#6e747c]">Recent</p>
      {#each threads as thread (thread.id)}
        <button
          type="button"
          onclick={() => (activeThreadId = thread.id)}
          class="w-full block px-3 py-2 rounded-full text-[13px] truncate text-left border-0 cursor-pointer"
          class:nav-item-active={thread.id === activeThreadId}
          class:font-medium={thread.id === activeThreadId}
          class:nav-item={thread.id !== activeThreadId}
          class:bg-transparent={thread.id !== activeThreadId}
        >
          {thread.title}
        </button>
      {/each}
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
      title={activeThread.title}
      showSidebarToggle={!sidebarOpen}
      onToggleSidebar={() => (sidebarOpen = !sidebarOpen)}
    >
      {#snippet actions()}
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

    <section class="flex-1 overflow-y-auto quiet-scroll px-5 md:px-8 pt-6 pb-36">
      <div class="max-w-3xl mx-auto space-y-8">
        {#each messages as msg (msg.id)}
          {#if msg.role === 'user'}
            <div class="flex justify-end">
              <div class="user-bubble rounded-3xl rounded-tr-md px-5 py-3.5 max-w-[78%] text-[15px] leading-relaxed">
                {msg.text}
              </div>
            </div>
          {:else}
            <article class="space-y-4 text-[15px] leading-[1.7] text-[#e8eaed]">
              <p>{msg.text}</p>
              {#if msg.bullets}
                <ul class="list-disc pl-5 space-y-2 text-[#d2d6dc]">
                  {#each msg.bullets as bullet}
                    <li>
                      <strong class="font-medium text-[#e8eaed]">{bullet.label}</strong>
                      {' '}{bullet.detail}
                    </li>
                  {/each}
                </ul>
              {/if}
            </article>
          {/if}
        {/each}
      </div>
    </section>

    <ChatComposer bind:value={draft} onSend={handleSend} />
  </main>
</div>
