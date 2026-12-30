<script lang="ts">
  import { router } from './lib/router.svelte'
  import ChatPage from './lib/pages/ChatPage.svelte'
  import AccountPage from './lib/pages/AccountPage.svelte'
  import LoginPage from './lib/pages/LoginPage.svelte'
  import RegisterPage from './lib/pages/RegisterPage.svelte'
  import Verify2FAPage from './lib/pages/Verify2FAPage.svelte'
  import VerifyEmailPage from './lib/pages/VerifyEmailPage.svelte'
  import ViewsPage from './lib/pages/ViewsPage.svelte'
</script>

<div class="ambient-glow" aria-hidden="true"></div>

{#if router.path === '/login'}
  <LoginPage />
{:else if router.path === '/register'}
  <RegisterPage />
{:else if router.path === '/verify-2fa'}
  <Verify2FAPage />
{:else if router.path === '/verify-email'}
  <VerifyEmailPage />
{:else if router.path === '/account'}
  <AccountPage />
{:else if router.path === '/views'}
  <ViewsPage />
{:else}
  <ChatPage />
{/if}
