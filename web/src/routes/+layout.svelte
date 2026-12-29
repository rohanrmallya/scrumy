<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';
  import { afterNavigate } from '$app/navigation';
  import { user, checkUser, logout } from '$lib/auth';
  import { theme, setTheme, watchSystemTheme } from '$lib/theme';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';

  let { children } = $props();

  let menuOpen = $state(false);
  let menuEl = $state<HTMLDivElement>();
  let triggerEl = $state<HTMLButtonElement>();

  afterNavigate(() => {
    menuOpen = false;
  });

  function handleWindowClick(e: MouseEvent) {
    if (menuOpen && !menuEl?.contains(e.target as Node)) menuOpen = false;
  }

  function handleWindowKeydown(e: KeyboardEvent) {
    if (menuOpen && e.key === 'Escape') {
      menuOpen = false;
      triggerEl?.focus();
    }
  }

  onMount(() => {
    checkUser();
    return watchSystemTheme();
  });

  async function handleLogout() {
    await logout();
    window.location.href = '/';
  }
</script>

<svelte:window onclick={handleWindowClick} onkeydown={handleWindowKeydown} />

<div class="page-shell">
  <nav class="navbar">
    <a href="/" class="navbar-brand" title="All teams">
      <span class="logo-icon">S</span>
      Scrumy
    </a>
    <div class="grow"></div>

    <button
      type="button"
      class="btn-icon"
      aria-label="Switch to {$theme === 'dark' ? 'light' : 'dark'} mode"
      title="Switch to {$theme === 'dark' ? 'light' : 'dark'} mode"
      onclick={() => setTheme($theme === 'dark' ? 'light' : 'dark')}
    >
      <Icon name={$theme === 'dark' ? 'sun' : 'moon'} size={16} />
    </button>

    {#if $user}
      <div class="user-menu" bind:this={menuEl}>
        <button
          bind:this={triggerEl}
          class="btn btn-ghost btn-sm"
          aria-expanded={menuOpen}
          aria-controls="user-menu-panel"
          onclick={() => (menuOpen = !menuOpen)}
        >
          <Avatar name={$user.username} small />
          {$user.username}
          <Icon name="chevron-down" size={13} />
        </button>
        {#if menuOpen}
          <div class="user-menu-panel" id="user-menu-panel">
            {#if $user.role === 'admin'}
              <a href="/admin/users" class="btn btn-ghost btn-sm" onclick={() => (menuOpen = false)}>Admin console</a>
            {/if}
            <a href="/change-password" class="btn btn-ghost btn-sm" onclick={() => (menuOpen = false)}>Change password</a>
            <button class="btn btn-ghost btn-sm" onclick={handleLogout}>Log out</button>
          </div>
        {/if}
      </div>
    {:else}
      <a href="/login" class="btn btn-ghost btn-sm">Log in</a>
    {/if}
  </nav>
  <main class="grow">
    {@render children()}
  </main>
</div>

<style>
  .user-menu { position: relative; }
  .user-menu-panel {
    position: absolute;
    top: calc(100% + var(--sp-2));
    right: 0;
    min-width: 180px;
    padding: var(--sp-1);
    display: flex;
    flex-direction: column;
    background: var(--c-surface);
    border: 1px solid var(--c-border);
    border-radius: var(--r-md);
    box-shadow: var(--shadow-pop);
  }
  .user-menu-panel .btn { width: 100%; justify-content: flex-start; }
</style>
