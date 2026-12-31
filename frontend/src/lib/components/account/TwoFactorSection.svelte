<script lang="ts">
  import QRCode from 'qrcode'
  import { authApi } from '../../api/auth'
  import { ApiError } from '../../api/client'
  import { auth } from '../../stores/auth.svelte'

  let totpSecret = $state('')
  let totpQrDataUrl = $state('')
  let totpCode = $state('')
  let recoveryCodes = $state<string[]>([])
  let busy = $state(false)
  let message = $state('')
  let error = $state('')

  let disableOpen = $state(false)
  let disablePassword = $state('')
  let disableCode = $state('')
  let disableBusy = $state(false)
  let disableError = $state('')

  let stepUpCode = $state('')
  let stepUpBusy = $state(false)
  let stepUpMessage = $state('')
  let stepUpError = $state('')

  async function handleSetup() {
    message = ''
    error = ''
    busy = true
    try {
      const res = await authApi.setup2FA()
      totpSecret = res.secret
      totpQrDataUrl = await QRCode.toDataURL(res.otpauth_url, {
        width: 160,
        margin: 1,
      })
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Failed to initialize 2FA setup'
    } finally {
      busy = false
    }
  }

  async function handleEnable(event: SubmitEvent) {
    event.preventDefault()
    message = ''
    error = ''
    busy = true
    try {
      const res = await authApi.enable2FA(totpCode.trim())
      totpCode = ''
      totpSecret = ''
      totpQrDataUrl = ''
      recoveryCodes = res.recovery_codes ?? []
      message = res.message || 'Two-factor authentication enabled'
      await auth.refresh()
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Failed to enable 2FA'
    } finally {
      busy = false
    }
  }

  async function handleDisable(event: SubmitEvent) {
    event.preventDefault()
    message = ''
    error = ''
    disableError = ''
    disableBusy = true
    try {
      const res = await authApi.disable2FA(disablePassword, disableCode.trim())
      disablePassword = ''
      disableCode = ''
      disableOpen = false
      totpSecret = ''
      totpQrDataUrl = ''
      recoveryCodes = []
      message = res.message || 'Two-factor authentication disabled'
      await auth.refresh()
    } catch (err) {
      disableError = err instanceof ApiError ? err.message : 'Failed to disable 2FA'
    } finally {
      disableBusy = false
    }
  }

  async function handleStepUp(event: SubmitEvent) {
    event.preventDefault()
    stepUpMessage = ''
    stepUpError = ''
    stepUpBusy = true
    try {
      await authApi.verify2FA(stepUpCode.trim())
      stepUpCode = ''
      stepUpMessage = '2FA session verified'
    } catch (err) {
      stepUpError = err instanceof ApiError ? err.message : 'Invalid 2FA code'
    } finally {
      stepUpBusy = false
    }
  }

  function copyText(text: string) {
    navigator.clipboard?.writeText(text)
  }
</script>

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
          onclick={handleSetup}
          disabled={busy}
          class="btn btn-xs btn-subtle rounded-full h-8 px-3.5 text-xs font-medium"
        >
          {busy ? 'Loading...' : 'Initialize setup'}
        </button>
      {:else}
        <button
          type="button"
          onclick={() => {
            disableOpen = !disableOpen
            disableError = ''
          }}
          disabled={disableBusy}
          class="btn btn-xs btn-danger-subtle rounded-full h-8 px-3.5 text-xs font-medium"
        >
          {disableOpen ? 'Cancel' : 'Disable 2FA'}
        </button>
      {/if}
    </div>
  </div>

  {#if message}
    <p class="text-xs text-[#81c995]">{message}</p>
  {/if}
  {#if error}
    <p class="text-xs text-[#f28b82]">{error}</p>
  {/if}

  {#if auth.user?.totp_enabled && disableOpen}
    <form onsubmit={handleDisable} class="glass-sheet rounded-2xl p-4 space-y-3 border border-[#f28b82]/20">
      <div>
        <p class="text-xs font-medium text-[#f28b82]">Confirm disabling 2FA</p>
        <p class="text-[11px] text-[#9aa0a6] mt-0.5">
          Enter your current password and a valid 6-digit authenticator or recovery code.
        </p>
      </div>
      {#if disableError}
        <p class="text-xs text-[#f28b82]">{disableError}</p>
      {/if}
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <input
          type="password"
          bind:value={disablePassword}
          placeholder="Current password"
          autocomplete="current-password"
          required
          disabled={disableBusy}
          class="input field-input h-10 rounded-xl px-3.5 text-sm"
        />
        <input
          type="text"
          bind:value={disableCode}
          placeholder="6-digit code or recovery code"
          required
          disabled={disableBusy}
          class="input field-input h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
        />
      </div>
      <div class="flex justify-end gap-2">
        <button
          type="button"
          onclick={() => {
            disableOpen = false
            disablePassword = ''
            disableCode = ''
            disableError = ''
          }}
          disabled={disableBusy}
          class="btn btn-sm btn-ghost h-9 px-4 rounded-full text-xs text-[#9aa0a6]"
        >
          Cancel
        </button>
        <button
          type="submit"
          disabled={disableBusy}
          class="btn btn-sm btn-danger-subtle h-9 px-5 rounded-full text-xs font-medium"
        >
          {disableBusy ? 'Disabling...' : 'Confirm disable'}
        </button>
      </div>
    </form>
  {/if}

  {#if auth.user?.totp_enabled}
    <form onsubmit={handleStepUp} class="glass-sheet rounded-2xl p-4 space-y-3">
      <div>
        <p class="text-xs font-medium text-[#e8eaed]">Verify 2FA for sensitive actions</p>
        <p class="text-[11px] text-[#9aa0a6] mt-0.5">
          Changing password or disabling 2FA requires a recent 2FA verification.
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
        <form onsubmit={handleEnable} class="flex flex-col sm:flex-row gap-2">
          <input
            type="text"
            name="code"
            bind:value={totpCode}
            placeholder="6-digit code"
            required
            disabled={busy}
            class="input field-input flex-1 h-10 rounded-xl px-3.5 text-sm font-mono tracking-widest"
          />
          <button
            type="submit"
            disabled={busy}
            class="btn btn-sm btn-accent h-10 px-5 rounded-full text-xs font-medium"
          >
            {busy ? 'Enabling...' : 'Enable 2FA'}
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
