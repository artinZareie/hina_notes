<script lang="ts">
  import { router, type RoutePath } from '../router.svelte'

  interface ViewItem {
    path: RoutePath
    title: string
    subtitle: string
  }

  const views: ViewItem[] = [
    {
      path: '/chat',
      title: 'Chat Workspace',
      subtitle: 'Full-screen open canvas, collapsible sidebar, borderless responses, floating glass composer.',
    },
    {
      path: '/login',
      title: 'Sign In',
      subtitle: 'POST /api/v1/users/auth/login',
    },
    {
      path: '/register',
      title: 'Create Account',
      subtitle: 'POST /api/v1/users/auth/register',
    },
    {
      path: '/verify-2fa',
      title: 'Two-Factor Verification',
      subtitle: 'POST /api/v1/users/auth/2fa/verify',
    },
    {
      path: '/verify-email',
      title: 'Email Verification',
      subtitle: 'GET / POST /api/v1/users/verify_email',
    },
    {
      path: '/account',
      title: 'Account & Security',
      subtitle: 'Profile, password, TOTP setup & recovery codes, logout, account deletion.',
    },
  ]
</script>

<div class="min-h-screen w-screen flex flex-col">
  <header class="h-14 px-6 flex items-center justify-between shrink-0">
    <span class="text-[15px] font-medium tracking-tight text-[#e8eaed]">Hina Notes</span>
    <button
      type="button"
      onclick={() => router.navigate('/chat')}
      class="btn btn-xs btn-accent rounded-full h-8 px-4 text-xs font-medium"
    >
      Open chat
    </button>
  </header>

  <main class="flex-1 flex items-center justify-center px-6 pb-16">
    <div class="w-full max-w-3xl">
      <h1 class="text-2xl font-medium tracking-tight text-[#e8eaed]">Routes</h1>
      <p class="mt-1.5 text-sm text-[#9aa0a6]">Svelte 5 + Tailwind CSS v4 + daisyUI v5 views.</p>

      <div class="mt-8 divide-y divide-white/[0.06]">
        {#each views as item (item.path)}
          <button
            type="button"
            onclick={() => router.navigate(item.path)}
            class="w-full py-4 flex items-center justify-between group bg-transparent border-0 cursor-pointer text-left"
          >
            <div>
              <p class="text-sm font-medium text-[#e8eaed] group-hover:text-[#a8c7fa] transition-colors">
                {item.title}
              </p>
              <p class="text-xs text-[#9aa0a6] mt-0.5">{item.subtitle}</p>
            </div>
            <span class="text-xs text-[#9aa0a6] group-hover:text-[#a8c7fa] font-mono">
              {item.path} &rarr;
            </span>
          </button>
        {/each}
      </div>
    </div>
  </main>
</div>
