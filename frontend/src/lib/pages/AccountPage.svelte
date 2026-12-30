<script lang="ts">
  import Sidebar from '../components/Sidebar.svelte'
  import Header from '../components/Header.svelte'
  import { router } from '../router.svelte'

  type SectionId = 'profile' | 'password' | 'totp' | 'danger'

  let sidebarOpen = $state(true)
  let activeSection = $state<SectionId>('profile')
  let displayName = $state('Hina Amano')
  let currentPassword = $state('')
  let newPassword = $state('')
  let totpCode = $state('')

  const recoveryCodes = [
    '9K4M-2X8P',
    '7Q1V-5N3L',
    '4W8T-9C2R',
    '6H3B-1D7F',
    '2P9J-8M4Z',
    '5L6Y-3K1S',
    '8R2C-4V9N',
    '1T7D-6W5Q',
  ]

  function prevent(event: SubmitEvent) {
    event.preventDefault()
  }
</script>

<div class="flex h-screen w-screen overflow-hidden">
  <Sidebar
    open={sidebarOpen}
    onToggle={() => (sidebarOpen = !sidebarOpen)}
    onTitleClick={() => router.navigate('/chat')}
  >
    <nav class="flex-1 overflow-y-auto quiet-scroll px-2.5 py-2 space-y-0.5">
      <button
        type="button"
        onclick={() => router.navigate('/chat')}
        class="nav-item w-full flex items-center gap-2.5 px-3 py-2 rounded-full text-[13px] mb-3 bg-transparent border-0 cursor-pointer text-left"
      >
        <svg class="w-4 h-4 shrink-0" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8">
          <polyline points="15 18 9 12 15 6"></polyline>
        </svg>
        <span>Back to chat</span>
      </button>

      <p class="px-3 pt-1 pb-1.5 text-[11px] font-medium text-[#6e747c]">Settings</p>

      <a
        href="#profile"
        onclick={() => (activeSection = 'profile')}
        class="block px-3 py-2 rounded-full text-[13px]"
        class:nav-item-active={activeSection === 'profile'}
        class:font-medium={activeSection === 'profile'}
        class:nav-item={activeSection !== 'profile'}
      >
        Profile
      </a>
      <a
        href="#password"
        onclick={() => (activeSection = 'password')}
        class="block px-3 py-2 rounded-full text-[13px]"
        class:nav-item-active={activeSection === 'password'}
        class:font-medium={activeSection === 'password'}
        class:nav-item={activeSection !== 'password'}
      >
        Password
      </a>
      <a
        href="#totp"
        onclick={() => (activeSection = 'totp')}
        class="block px-3 py-2 rounded-full text-[13px]"
        class:nav-item-active={activeSection === 'totp'}
        class:font-medium={activeSection === 'totp'}
        class:nav-item={activeSection !== 'totp'}
      >
        Two-Factor Auth
      </a>
      <a
        href="#danger"
        onclick={() => (activeSection = 'danger')}
        class="block px-3 py-2 rounded-full text-[13px] text-[#f28b82] hover:bg-white/[0.05]"
      >
        Delete Account
      </a>
    </nav>

    {#snippet footer()}
      <div class="p-3 space-y-1.5 text-xs">
        <div class="flex items-center justify-between px-2.5 py-1 text-[#9aa0a6]">
          <span>Email</span>
          <span class="text-[#81c995]">Verified</span>
        </div>
        <div class="flex items-center justify-between px-2.5 py-1 text-[#9aa0a6]">
          <span>2FA</span>
          <span class="text-[#a8c7fa]">Enabled</span>
        </div>
        <button
          type="button"
          onclick={() => router.navigate('/login')}
          class="btn btn-sm btn-subtle w-full rounded-full mt-2 text-xs font-medium"
        >
          Log out
        </button>
      </div>
    {/snippet}
  </Sidebar>

  <main class="flex-1 flex flex-col h-full min-w-0">
    <Header
      title="Account & Security"
      showSidebarToggle={!sidebarOpen}
      onToggleSidebar={() => (sidebarOpen = !sidebarOpen)}
    >
      {#snippet actions()}
        <button type="button" class="btn btn-xs btn-subtle rounded-full h-8 px-3.5 text-xs font-medium">
          Resend verification
        </button>
      {/snippet}
    </Header>

    <div class="flex-1 overflow-y-auto quiet-scroll px-6 md:px-12 py-8">
      <div class="max-w-3xl mx-auto space-y-12 pb-16">
        <section id="profile" class="space-y-5">
          <div>
            <h1 class="text-lg font-medium text-[#e8eaed]">Profile</h1>
            <p class="mt-1 text-xs text-[#9aa0a6]">Manage your display name and email identity.</p>
          </div>
          <form onsubmit={prevent} class="space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Display name</span>
                <input
                  type="text"
                  name="name"
                  bind:value={displayName}
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Email address</span>
                <input
                  type="email"
                  value="hina@example.com"
                  disabled
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm opacity-60"
                />
              </label>
            </div>
            <div class="flex justify-end">
              <button type="submit" class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium">
                Save changes
              </button>
            </div>
          </form>
        </section>

        <hr class="border-white/[0.06]" />

        <section id="password" class="space-y-5">
          <div>
            <h2 class="text-lg font-medium text-[#e8eaed]">Password</h2>
            <p class="mt-1 text-xs text-[#9aa0a6]">Change your current account password.</p>
          </div>
          <form onsubmit={prevent} class="space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Current password</span>
                <input
                  type="password"
                  name="current_password"
                  bind:value={currentPassword}
                  placeholder="Current password"
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">New password</span>
                <input
                  type="password"
                  name="new_password"
                  bind:value={newPassword}
                  placeholder="New password"
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
            </div>
            <div class="flex justify-end">
              <button type="submit" class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium">
                Update password
              </button>
            </div>
          </form>
        </section>

        <hr class="border-white/[0.06]" />

        <section id="totp" class="space-y-6">
          <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
            <div>
              <h2 class="text-lg font-medium text-[#e8eaed]">Two-Factor Authentication</h2>
              <p class="mt-1 text-xs text-[#9aa0a6]">Use an authenticator app and backup recovery codes.</p>
            </div>
            <div class="flex items-center gap-2">
              <button type="button" class="btn btn-xs btn-subtle rounded-full h-8 px-3.5 text-xs font-medium">
                Initialize setup
              </button>
              <button type="button" class="btn btn-xs btn-danger-subtle rounded-full h-8 px-3.5 text-xs font-medium">
                Disable 2FA
              </button>
            </div>
          </div>

          <div class="glass-sheet rounded-2xl p-5 flex flex-col sm:flex-row gap-6 items-start">
            <div class="w-32 h-32 rounded-xl bg-white p-2.5 shrink-0">
              <svg class="w-full h-full text-neutral-900" viewBox="0 0 100 100" fill="currentColor">
                <rect x="6" y="6" width="28" height="28" rx="4" fill="none" stroke="currentColor" stroke-width="6"></rect>
                <rect x="14" y="14" width="12" height="12" rx="2"></rect>
                <rect x="66" y="6" width="28" height="28" rx="4" fill="none" stroke="currentColor" stroke-width="6"></rect>
                <rect x="74" y="14" width="12" height="12" rx="2"></rect>
                <rect x="6" y="66" width="28" height="28" rx="4" fill="none" stroke="currentColor" stroke-width="6"></rect>
                <rect x="14" y="74" width="12" height="12" rx="2"></rect>
                <rect x="44" y="10" width="8" height="8"></rect>
                <rect x="44" y="26" width="8" height="14"></rect>
                <rect x="44" y="48" width="12" height="12"></rect>
                <rect x="64" y="44" width="10" height="10"></rect>
                <rect x="80" y="44" width="12" height="8"></rect>
                <rect x="44" y="70" width="10" height="22"></rect>
                <rect x="62" y="66" width="14" height="10"></rect>
                <rect x="82" y="66" width="10" height="26"></rect>
                <rect x="62" y="82" width="14" height="10"></rect>
              </svg>
            </div>

            <div class="flex-1 w-full space-y-3.5">
              <div>
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Manual secret</span>
                <div class="flex gap-2">
                  <code class="flex-1 field-input rounded-xl px-3.5 py-2.5 text-xs text-[#e8eaed] tracking-wider">
                    JBSW Y3DP EHPK 3PXP
                  </code>
                  <button type="button" class="btn btn-sm btn-subtle h-10 px-3.5 rounded-xl text-xs">
                    Copy
                  </button>
                </div>
              </div>
              <form onsubmit={prevent} class="flex flex-col sm:flex-row gap-2">
                <input
                  type="text"
                  name="code"
                  bind:value={totpCode}
                  placeholder="6-digit code"
                  class="input field-input flex-1 h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
                />
                <button type="submit" class="btn btn-sm btn-accent h-10 px-5 rounded-full text-xs font-medium">
                  Enable 2FA
                </button>
              </form>
            </div>
          </div>

          <div>
            <div class="flex items-center justify-between mb-2.5">
              <span class="text-xs font-medium text-[#9aa0a6]">Recovery codes</span>
              <button type="button" class="btn btn-xs btn-ghost rounded-full text-xs text-[#a8c7fa] hover:bg-white/[0.06]">
                Copy all
              </button>
            </div>
            <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 font-mono text-xs text-[#d2d6dc]">
              {#each recoveryCodes as code}
                <div class="field-input rounded-xl py-2 px-3 text-center">{code}</div>
              {/each}
            </div>
          </div>
        </section>

        <hr class="border-white/[0.06]" />

        <section id="danger" class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div>
            <h2 class="text-base font-medium text-[#f28b82]">Delete account</h2>
            <p class="mt-1 text-xs text-[#9aa0a6]">Permanently remove your account and active sessions.</p>
          </div>
          <button type="button" class="btn btn-sm btn-danger-subtle rounded-full h-9 px-5 text-xs font-medium shrink-0">
            Delete account
          </button>
        </section>
      </div>
    </div>
  </main>
</div>
