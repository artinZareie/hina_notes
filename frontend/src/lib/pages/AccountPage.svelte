<script lang="ts">
  import { onMount } from 'svelte'
  import QRCode from 'qrcode'
  import Sidebar from '../components/Sidebar.svelte'
  import Header from '../components/Header.svelte'
  import { api, ApiError } from '../api'
  import { auth } from '../stores/auth.svelte'
  import { router } from '../router.svelte'

  type SectionId = 'profile' | 'learner-profile' | 'password' | 'totp' | 'danger'

  let sidebarOpen = $state(true)
  let activeSection = $state<SectionId>('profile')

  let displayName = $state(auth.user?.name ?? '')
  let profileSaving = $state(false)
  let profileMessage = $state('')
  let profileError = $state('')

  let learningLevel = $state('intermediate')
  let goals = $state('')
  let interests = $state('')
  let role = $state('')
  let background = $state('')
  let learnerLoading = $state(true)
  let learnerSaving = $state(false)
  let learnerMessage = $state('')
  let learnerError = $state('')

  let currentPassword = $state('')
  let newPassword = $state('')
  let passwordSaving = $state(false)
  let passwordMessage = $state('')
  let passwordError = $state('')

  let totpSecret = $state('')
  let totpQrDataUrl = $state('')
  let totpCode = $state('')
  let recoveryCodes = $state<string[]>([])
  let totpBusy = $state(false)
  let totpMessage = $state('')
  let totpError = $state('')

  let stepUpCode = $state('')
  let stepUpBusy = $state(false)
  let stepUpMessage = $state('')
  let stepUpError = $state('')

  let resendBusy = $state(false)
  let resendMessage = $state('')
  let resendError = $state('')

  let confirmDelete = $state(false)
  let deletePassword = $state('')
  let deleteCode = $state('')
  let deleteBusy = $state(false)
  let deleteError = $state('')

  $effect(() => {
    if (auth.user && !displayName) {
      displayName = auth.user.name
    }
  })

  onMount(async () => {
    learnerLoading = true
    try {
      const res = await api.getLearnerProfile()
      learningLevel = res.profile.learning_level || 'intermediate'
      goals = res.profile.goals
      interests = res.profile.interests
      role = res.profile.role
      background = res.profile.background
    } catch (err) {
      if (!(err instanceof ApiError && err.status === 404)) {
        learnerError = err instanceof ApiError ? err.message : 'Unable to load learner profile'
      }
    } finally {
      learnerLoading = false
    }
  })

  async function handleSaveProfile(event: SubmitEvent) {
    event.preventDefault()
    profileMessage = ''
    profileError = ''
    profileSaving = true
    try {
      const res = await api.updateProfile(displayName.trim())
      auth.setUser(res.user)
      displayName = res.user.name
      profileMessage = 'Profile updated'
    } catch (err) {
      profileError = err instanceof ApiError ? err.message : 'Failed to update profile'
    } finally {
      profileSaving = false
    }
  }

  async function handleSaveLearnerProfile(event: SubmitEvent) {
    event.preventDefault()
    learnerMessage = ''
    learnerError = ''
    learnerSaving = true
    try {
      const res = await api.upsertLearnerProfile({
        learning_level: learningLevel,
        goals: goals.trim(),
        interests: interests.trim(),
        role: role.trim(),
        background: background.trim(),
      })
      learningLevel = res.profile.learning_level
      goals = res.profile.goals
      interests = res.profile.interests
      role = res.profile.role
      background = res.profile.background
      learnerMessage = 'Learner profile saved'
    } catch (err) {
      learnerError = err instanceof ApiError ? err.message : 'Failed to save learner profile'
    } finally {
      learnerSaving = false
    }
  }

  async function handleChangePassword(event: SubmitEvent) {
    event.preventDefault()
    passwordMessage = ''
    passwordError = ''
    passwordSaving = true
    try {
      const res = await api.changePassword(currentPassword, newPassword)
      currentPassword = ''
      newPassword = ''
      passwordMessage = res.message || 'Password updated'
    } catch (err) {
      passwordError = err instanceof ApiError ? err.message : 'Failed to update password'
    } finally {
      passwordSaving = false
    }
  }

  async function handleResendVerification() {
    resendMessage = ''
    resendError = ''
    resendBusy = true
    try {
      const res = await api.resendVerificationEmail()
      resendMessage = res.message || 'Verification email sent'
    } catch (err) {
      resendError = err instanceof ApiError ? err.message : 'Failed to send verification email'
    } finally {
      resendBusy = false
    }
  }

  async function handleSetup2FA() {
    totpMessage = ''
    totpError = ''
    totpBusy = true
    try {
      const res = await api.setup2FA()
      totpSecret = res.secret
      totpQrDataUrl = await QRCode.toDataURL(res.otpauth_url, {
        width: 160,
        margin: 1,
      })
    } catch (err) {
      totpError = err instanceof ApiError ? err.message : 'Failed to initialize 2FA setup'
    } finally {
      totpBusy = false
    }
  }

  async function handleEnable2FA(event: SubmitEvent) {
    event.preventDefault()
    totpMessage = ''
    totpError = ''
    totpBusy = true
    try {
      const res = await api.enable2FA(totpCode.trim())
      totpCode = ''
      totpSecret = ''
      totpQrDataUrl = ''
      recoveryCodes = res.recovery_codes ?? []
      totpMessage = res.message || 'Two-factor authentication enabled'
      await auth.refresh()
    } catch (err) {
      totpError = err instanceof ApiError ? err.message : 'Failed to enable 2FA'
    } finally {
      totpBusy = false
    }
  }

  async function handleDisable2FA() {
    totpMessage = ''
    totpError = ''
    totpBusy = true
    try {
      const res = await api.disable2FA()
      totpSecret = ''
      totpQrDataUrl = ''
      recoveryCodes = []
      totpMessage = res.message || 'Two-factor authentication disabled'
      await auth.refresh()
    } catch (err) {
      totpError = err instanceof ApiError ? err.message : 'Failed to disable 2FA'
    } finally {
      totpBusy = false
    }
  }

  async function handleStepUp2FA(event: SubmitEvent) {
    event.preventDefault()
    stepUpMessage = ''
    stepUpError = ''
    stepUpBusy = true
    try {
      await api.verify2FA(stepUpCode.trim())
      stepUpCode = ''
      stepUpMessage = '2FA session verified for sensitive actions'
    } catch (err) {
      stepUpError = err instanceof ApiError ? err.message : 'Invalid 2FA code'
    } finally {
      stepUpBusy = false
    }
  }

  async function handleDeleteAccount(event: SubmitEvent) {
    event.preventDefault()
    deleteError = ''
    deleteBusy = true
    try {
      const code = auth.user?.totp_enabled ? deleteCode.trim() : undefined
      await api.deleteMe(deletePassword, code)
      auth.setUser(null)
      router.navigate('/login')
    } catch (err) {
      deleteError = err instanceof ApiError ? err.message : 'Failed to delete account'
    } finally {
      deleteBusy = false
    }
  }

  async function handleLogout() {
    await auth.logout()
    router.navigate('/login')
  }

  function copyText(text: string) {
    navigator.clipboard?.writeText(text)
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
        href="#learner-profile"
        onclick={() => (activeSection = 'learner-profile')}
        class="block px-3 py-2 rounded-full text-[13px]"
        class:nav-item-active={activeSection === 'learner-profile'}
        class:font-medium={activeSection === 'learner-profile'}
        class:nav-item={activeSection !== 'learner-profile'}
      >
        Learner Profile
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

        <section id="profile" class="space-y-5">
          <div>
            <h1 class="text-lg font-medium text-[#e8eaed]">Profile</h1>
            <p class="mt-1 text-xs text-[#9aa0a6]">Manage your display name and email identity.</p>
          </div>
          <form onsubmit={handleSaveProfile} class="space-y-4">
            {#if profileMessage}
              <p class="text-xs text-[#81c995]">{profileMessage}</p>
            {/if}
            {#if profileError}
              <p class="text-xs text-[#f28b82]">{profileError}</p>
            {/if}
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Display name</span>
                <input
                  type="text"
                  name="name"
                  bind:value={displayName}
                  required
                  disabled={profileSaving}
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Email address</span>
                <input
                  type="email"
                  value={auth.user?.email ?? ''}
                  disabled
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm opacity-60"
                />
              </label>
            </div>
            <div class="flex justify-end">
              <button
                type="submit"
                disabled={profileSaving}
                class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium"
              >
                {profileSaving ? 'Saving...' : 'Save changes'}
              </button>
            </div>
          </form>
        </section>

        <hr class="border-white/[0.06]" />

        <section id="learner-profile" class="space-y-5">
          <div>
            <h2 class="text-lg font-medium text-[#e8eaed]">Learner Profile</h2>
            <p class="mt-1 text-xs text-[#9aa0a6]">Tailor explanations to your level, goals, interests, and background.</p>
          </div>
          <form onsubmit={handleSaveLearnerProfile} class="space-y-4">
            {#if learnerMessage}
              <p class="text-xs text-[#81c995]">{learnerMessage}</p>
            {/if}
            {#if learnerError}
              <p class="text-xs text-[#f28b82]">{learnerError}</p>
            {/if}
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Learning level</span>
                <select
                  bind:value={learningLevel}
                  disabled={learnerLoading || learnerSaving}
                  class="select field-input w-full h-11 rounded-xl px-4 text-sm"
                >
                  <option value="beginner">Beginner</option>
                  <option value="intermediate">Intermediate</option>
                  <option value="advanced">Advanced</option>
                  <option value="expert">Expert</option>
                </select>
              </label>
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Role</span>
                <input
                  type="text"
                  bind:value={role}
                  placeholder="e.g. Computer Science student"
                  disabled={learnerLoading || learnerSaving}
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
            </div>
            <label class="block">
              <span class="block text-xs text-[#9aa0a6] mb-1.5">Learning goals</span>
              <input
                type="text"
                bind:value={goals}
                placeholder="e.g. Understand distributed systems and compilers"
                disabled={learnerLoading || learnerSaving}
                class="input field-input w-full h-11 rounded-xl px-4 text-sm"
              />
            </label>
            <label class="block">
              <span class="block text-xs text-[#9aa0a6] mb-1.5">Interests</span>
              <input
                type="text"
                bind:value={interests}
                placeholder="e.g. Systems programming, chess, physics analogies"
                disabled={learnerLoading || learnerSaving}
                class="input field-input w-full h-11 rounded-xl px-4 text-sm"
              />
            </label>
            <label class="block">
              <span class="block text-xs text-[#9aa0a6] mb-1.5">Background</span>
              <textarea
                bind:value={background}
                rows="3"
                placeholder="Briefly describe your prior experience..."
                disabled={learnerLoading || learnerSaving}
                class="textarea field-input w-full rounded-xl px-4 py-3 text-sm"
              ></textarea>
            </label>
            <div class="flex justify-end">
              <button
                type="submit"
                disabled={learnerLoading || learnerSaving}
                class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium"
              >
                {learnerSaving ? 'Saving...' : 'Save learner profile'}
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
          <form onsubmit={handleChangePassword} class="space-y-4">
            {#if passwordMessage}
              <p class="text-xs text-[#81c995]">{passwordMessage}</p>
            {/if}
            {#if passwordError}
              <p class="text-xs text-[#f28b82]">{passwordError}</p>
            {/if}
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <label class="block">
                <span class="block text-xs text-[#9aa0a6] mb-1.5">Current password</span>
                <input
                  type="password"
                  name="current_password"
                  bind:value={currentPassword}
                  placeholder="Current password"
                  required
                  disabled={passwordSaving}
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
                  required
                  disabled={passwordSaving}
                  class="input field-input w-full h-11 rounded-xl px-4 text-sm"
                />
              </label>
            </div>
            <div class="flex justify-end">
              <button
                type="submit"
                disabled={passwordSaving}
                class="btn btn-sm btn-accent rounded-full h-9 px-5 text-xs font-medium"
              >
                {passwordSaving ? 'Updating...' : 'Update password'}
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
              {#if !auth.user?.totp_enabled}
                <button
                  type="button"
                  onclick={handleSetup2FA}
                  disabled={totpBusy}
                  class="btn btn-xs btn-subtle rounded-full h-8 px-3.5 text-xs font-medium"
                >
                  {totpBusy ? 'Loading...' : 'Initialize setup'}
                </button>
              {:else}
                <button
                  type="button"
                  onclick={handleDisable2FA}
                  disabled={totpBusy}
                  class="btn btn-xs btn-danger-subtle rounded-full h-8 px-3.5 text-xs font-medium"
                >
                  {totpBusy ? 'Disabling...' : 'Disable 2FA'}
                </button>
              {/if}
            </div>
          </div>

          {#if totpMessage}
            <p class="text-xs text-[#81c995]">{totpMessage}</p>
          {/if}
          {#if totpError}
            <p class="text-xs text-[#f28b82]">{totpError}</p>
          {/if}

          {#if auth.user?.totp_enabled}
            <form onsubmit={handleStepUp2FA} class="glass-sheet rounded-2xl p-4 space-y-3">
              <div>
                <p class="text-xs font-medium text-[#e8eaed]">Verify 2FA for sensitive actions</p>
                <p class="text-[11px] text-[#9aa0a6] mt-0.5">
                  Changing password, disabling 2FA, or deleting your account requires a fresh 2FA check.
                </p>
              </div>
              {#if stepUpMessage}
                <p class="text-xs text-[#81c995]">{stepUpMessage}</p>
              {/if}
              {#if stepUpError}
                <p class="text-xs text-[#f28b82]">{stepUpError}</p>
              {/if}
              <div class="flex flex-col sm:flex-row gap-2">
                <input
                  type="text"
                  bind:value={stepUpCode}
                  placeholder="6-digit code or recovery code"
                  required
                  disabled={stepUpBusy}
                  class="input field-input flex-1 h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
                />
                <button
                  type="submit"
                  disabled={stepUpBusy}
                  class="btn btn-sm btn-accent h-10 px-5 rounded-full text-xs font-medium"
                >
                  {stepUpBusy ? 'Verifying...' : 'Verify session'}
                </button>
              </div>
            </form>
          {/if}

          {#if totpSecret}
            <div class="glass-sheet rounded-2xl p-5 flex flex-col sm:flex-row gap-6 items-start">
              {#if totpQrDataUrl}
                <div class="w-36 h-36 rounded-xl bg-white p-2 shrink-0 flex items-center justify-center">
                  <img src={totpQrDataUrl} alt="TOTP QR code" class="w-full h-full" />
                </div>
              {/if}

              <div class="flex-1 w-full space-y-3.5">
                <div>
                  <span class="block text-xs text-[#9aa0a6] mb-1.5">Manual secret</span>
                  <div class="flex gap-2">
                    <code class="flex-1 field-input rounded-xl px-3.5 py-2.5 text-xs text-[#e8eaed] tracking-wider break-all">
                      {totpSecret}
                    </code>
                    <button
                      type="button"
                      onclick={() => copyText(totpSecret)}
                      class="btn btn-sm btn-subtle h-10 px-3.5 rounded-xl text-xs"
                    >
                      Copy
                    </button>
                  </div>
                </div>
                <form onsubmit={handleEnable2FA} class="flex flex-col sm:flex-row gap-2">
                  <input
                    type="text"
                    name="code"
                    bind:value={totpCode}
                    placeholder="6-digit code"
                    required
                    disabled={totpBusy}
                    class="input field-input flex-1 h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
                  />
                  <button
                    type="submit"
                    disabled={totpBusy}
                    class="btn btn-sm btn-accent h-10 px-5 rounded-full text-xs font-medium"
                  >
                    {totpBusy ? 'Enabling...' : 'Enable 2FA'}
                  </button>
                </form>
              </div>
            </div>
          {/if}

          {#if recoveryCodes.length > 0}
            <div>
              <div class="flex items-center justify-between mb-2.5">
                <span class="text-xs font-medium text-[#9aa0a6]">Save these recovery codes now</span>
                <button
                  type="button"
                  onclick={() => copyText(recoveryCodes.join('\n'))}
                  class="btn btn-xs btn-ghost rounded-full text-xs text-[#a8c7fa] hover:bg-white/[0.06]"
                >
                  Copy all
                </button>
              </div>
              <div class="grid grid-cols-2 sm:grid-cols-4 gap-2 font-mono text-xs text-[#d2d6dc]">
                {#each recoveryCodes as code}
                  <div class="field-input rounded-xl py-2 px-3 text-center">{code}</div>
                {/each}
              </div>
            </div>
          {/if}
        </section>

        <hr class="border-white/[0.06]" />

        <section id="danger" class="space-y-4">
          <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
            <div>
              <h2 class="text-base font-medium text-[#f28b82]">Delete account</h2>
              <p class="mt-1 text-xs text-[#9aa0a6]">Permanently remove your account and active sessions.</p>
            </div>
            {#if !confirmDelete}
              <button
                type="button"
                onclick={() => {
                  confirmDelete = true
                  deleteError = ''
                }}
                class="btn btn-sm btn-danger-subtle rounded-full h-9 px-5 text-xs font-medium shrink-0"
              >
                Delete account
              </button>
            {/if}
          </div>

          {#if confirmDelete}
            <form onsubmit={handleDeleteAccount} class="glass-sheet rounded-2xl p-5 space-y-4">
              <p class="text-xs text-[#d2d6dc]">
                Re-enter your password{auth.user?.totp_enabled ? ' and a fresh 2FA or recovery code' : ''} to permanently delete your account.
              </p>

              {#if deleteError}
                <p class="text-xs text-[#f28b82]">{deleteError}</p>
              {/if}

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <label class="block">
                  <span class="block text-xs text-[#9aa0a6] mb-1.5">Current password</span>
                  <input
                    type="password"
                    bind:value={deletePassword}
                    placeholder="Enter your password"
                    required
                    disabled={deleteBusy}
                    class="input field-input w-full h-10 rounded-xl px-3.5 text-sm"
                  />
                </label>

                {#if auth.user?.totp_enabled}
                  <label class="block">
                    <span class="block text-xs text-[#9aa0a6] mb-1.5">2FA or recovery code</span>
                    <input
                      type="text"
                      bind:value={deleteCode}
                      placeholder="000 000"
                      autocomplete="one-time-code"
                      required
                      disabled={deleteBusy}
                      class="input field-input w-full h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
                    />
                  </label>
                {/if}
              </div>

              <div class="flex items-center justify-end gap-2">
                <button
                  type="button"
                  onclick={() => {
                    confirmDelete = false
                    deletePassword = ''
                    deleteCode = ''
                    deleteError = ''
                  }}
                  disabled={deleteBusy}
                  class="btn btn-sm btn-subtle rounded-full h-9 px-4 text-xs font-medium"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={deleteBusy}
                  class="btn btn-sm btn-danger-subtle rounded-full h-9 px-5 text-xs font-medium"
                >
                  {deleteBusy ? 'Deleting...' : 'Confirm delete'}
                </button>
              </div>
            </form>
          {/if}
        </section>
      </div>
    </div>
  </main>
</div>
