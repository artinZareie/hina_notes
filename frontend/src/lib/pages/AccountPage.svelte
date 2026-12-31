<script lang="ts">
  import Sidebar from '../components/Sidebar.svelte'
  import Header from '../components/Header.svelte'
  import ProfileSection from '../components/account/ProfileSection.svelte'
  import LearnerProfileSection from '../components/account/LearnerProfileSection.svelte'
  import PasswordSection from '../components/account/PasswordSection.svelte'
  import TwoFactorSection from '../components/account/TwoFactorSection.svelte'
  import DeleteAccountSection from '../components/account/DeleteAccountSection.svelte'
  import { authApi } from '../api/auth'
  import { ApiError } from '../api/client'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  type SectionId = 'profile' | 'learner-profile' | 'password' | 'totp' | 'danger'

  let sidebarOpen = $state(true)
  let activeSection = $state<SectionId>('profile')
  let resendBusy = $state(false)
  let resendMessage = $state('')
  let resendError = $state('')

  async function handleResendVerification() {
    resendMessage = ''
    resendError = ''
    resendBusy = true
    try {
      const res = await authApi.resendVerificationEmail()
      resendMessage = res.message || 'Verification email sent'
    } catch (err) {
      resendError = err instanceof ApiError ? err.message : 'Failed to send verification email'
    } finally {
      resendBusy = false
    }
  }

  async function handleLogout() {
    await auth.logout()
    router.navigate('/login')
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
        class={`block px-3 py-2 rounded-full text-[13px] ${
          activeSection === 'profile' ? 'nav-item-active font-medium' : 'nav-item'
        }`}
      >
        Profile
      </a>
      <a
        href="#learner-profile"
        onclick={() => (activeSection = 'learner-profile')}
        class={`block px-3 py-2 rounded-full text-[13px] ${
          activeSection === 'learner-profile' ? 'nav-item-active font-medium' : 'nav-item'
        }`}
      >
        Learner Profile
      </a>
      <a
        href="#password"
        onclick={() => (activeSection = 'password')}
        class={`block px-3 py-2 rounded-full text-[13px] ${
          activeSection === 'password' ? 'nav-item-active font-medium' : 'nav-item'
        }`}
      >
        Password
      </a>
      <a
        href="#totp"
        onclick={() => (activeSection = 'totp')}
        class={`block px-3 py-2 rounded-full text-[13px] ${
          activeSection === 'totp' ? 'nav-item-active font-medium' : 'nav-item'
        }`}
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
          {#if auth.user?.email_verified_at}
            <span class="text-[#81c995]">Verified</span>
          {:else}
            <span class="text-[#f28b82]">Unverified</span>
          {/if}
        </div>
        <div class="flex items-center justify-between px-2.5 py-1 text-[#9aa0a6]">
          <span>2FA</span>
          {#if auth.user?.totp_enabled}
            <span class="text-[#a8c7fa]">Enabled</span>
          {:else}
            <span class="text-[#9aa0a6]">Off</span>
          {/if}
        </div>
        <div class="flex items-center justify-between px-2.5 py-1 text-[#9aa0a6]">
          <span>Terms</span>
          <span class="font-mono text-[#d2d6dc]">
            {auth.user?.terms_version ? `v${auth.user.terms_version}` : 'Pending'}
          </span>
        </div>
        <button
          type="button"
          onclick={handleLogout}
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
        {#if !auth.user?.email_verified_at}
          <button
            type="button"
            onclick={handleResendVerification}
            disabled={resendBusy}
            class="btn btn-xs btn-subtle rounded-full h-8 px-3.5 text-xs font-medium"
          >
            {resendBusy ? 'Sending...' : 'Resend verification'}
          </button>
          <button
            type="button"
            onclick={() => router.navigate('/verify-email')}
            class="btn btn-xs btn-accent rounded-full h-8 px-3.5 text-xs font-medium"
          >
            Verify email
          </button>
        {/if}
      {/snippet}
    </Header>

    <div class="flex-1 overflow-y-auto quiet-scroll px-6 md:px-12 py-8">
      <div class="max-w-3xl mx-auto space-y-12 pb-16">
        {#if resendMessage}
          <div class="rounded-xl px-4 py-2.5 text-xs bg-[#81c995]/10 text-[#81c995] border border-[#81c995]/25">
            {resendMessage}
          </div>
        {/if}
        {#if resendError}
          <div class="rounded-xl px-4 py-2.5 text-xs bg-[#f28b82]/10 text-[#f28b82] border border-[#f28b82]/25">
            {resendError}
          </div>
        {/if}

        <ProfileSection />
        <hr class="border-white/[0.06]" />
        <LearnerProfileSection />
        <hr class="border-white/[0.06]" />
        <PasswordSection />
        <hr class="border-white/[0.06]" />
        <TwoFactorSection />
        <hr class="border-white/[0.06]" />
        <DeleteAccountSection />
      </div>
    </div>
  </main>
</div>
