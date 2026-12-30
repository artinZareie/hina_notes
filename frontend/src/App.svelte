<script lang="ts">
  import { onMount } from 'svelte'
  import { router } from './lib/router.svelte'
  import { auth } from './lib/stores/auth.svelte'
  import ChatPage from './lib/pages/ChatPage.svelte'
  import AccountPage from './lib/pages/AccountPage.svelte'
  import ConsentPage from './lib/pages/ConsentPage.svelte'
  import OnboardingPage from './lib/pages/OnboardingPage.svelte'
  import LoginPage from './lib/pages/LoginPage.svelte'
  import RegisterPage from './lib/pages/RegisterPage.svelte'
  import Verify2FAPage from './lib/pages/Verify2FAPage.svelte'
  import VerifyEmailPage from './lib/pages/VerifyEmailPage.svelte'
  import ViewsPage from './lib/pages/ViewsPage.svelte'

  onMount(() => {
    auth.init()
  })

  $effect(() => {
    if (auth.loading) return
    const path = router.path
    const isProtected =
      path === '/' ||
      path === '/chat' ||
      path === '/account' ||
      path === '/consent' ||
      path === '/onboarding'
    const isGuestOnly = path === '/login' || path === '/register'

    if (isProtected && !auth.user) {
      router.navigate('/login')
    } else if (isGuestOnly && auth.user) {
      if (auth.needsConsent) {
        router.navigate('/consent')
      } else if (auth.needsProfile) {
        router.navigate('/onboarding')
      } else {
        router.navigate('/chat')
      }
    } else if (auth.user && auth.needsConsent && (path === '/' || path === '/chat' || path === '/account' || path === '/onboarding')) {
      router.navigate('/consent')
    } else if (auth.user && !auth.needsConsent && auth.needsProfile && (path === '/' || path === '/chat' || path === '/account' || path === '/consent')) {
      router.navigate('/onboarding')
    } else if (auth.user && !auth.needsConsent && !auth.needsProfile && (path === '/consent' || path === '/onboarding')) {
      router.navigate('/chat')
    }
  })
</script>

<div class="ambient-glow" aria-hidden="true"></div>

{#if auth.loading}
  <div class="h-screen w-screen flex items-center justify-center">
    <span class="loading loading-spinner loading-md text-[#a8c7fa]"></span>
  </div>
{:else if router.path === '/login'}
  <LoginPage />
{:else if router.path === '/register'}
  <RegisterPage />
{:else if router.path === '/verify-2fa'}
  <Verify2FAPage />
{:else if router.path === '/verify-email'}
  <VerifyEmailPage />
{:else if router.path === '/consent'}
  <ConsentPage />
{:else if router.path === '/onboarding'}
  <OnboardingPage />
{:else if router.path === '/account'}
  <AccountPage />
{:else if router.path === '/views'}
  <ViewsPage />
{:else}
  <ChatPage />
{/if}
