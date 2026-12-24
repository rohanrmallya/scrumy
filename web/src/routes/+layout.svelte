<script lang="ts">
  import '../app.css';
  import { onMount } from 'svelte';
  import { afterNavigate } from '$app/navigation';
  import { user, checkUser, logout } from '$lib/auth';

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
      <div class="logo-icon">S</div>
      Scrumy
    </a>
    <div style="flex:1"></div>

    {#if $user}
      <div class="user-menu" bind:this={menuEl}>
        <button
          bind:this={triggerEl}
          class="btn btn-ghost btn-sm"
          aria-expanded={menuOpen}
          aria-controls="user-menu-panel"
          onclick={() => (menuOpen = !menuOpen)}
        >
          Hi, {$user.username}
          <span aria-hidden="true">▾</span>
        </button>
        {#if menuOpen}
          <div class="user-menu-panel card" id="user-menu-panel">
            {#if $user.role === 'admin'}
              <a href="/admin/users" class="btn btn-ghost btn-sm" onclick={() => (menuOpen = false)}>Users</a>
            {/if}
            <a href="/change-password" class="btn btn-ghost btn-sm" onclick={() => (menuOpen = false)}>Change password</a>
            <button class="btn btn-ghost btn-sm" onclick={handleLogout}>Logout</button>
          </div>
        {/if}
      </div>
    {:else}
      <a href="/login" class="btn btn-ghost btn-sm">Login</a>
    {/if}
  </nav>
  <main style="flex:1">
    {@render children()}
  </main>
</div>

<style>
  .user-menu {
    position: relative;
  }
  .user-menu-panel {
    position: absolute;
    top: calc(100% + var(--sp-2));
    right: 0;
    min-width: 180px;
    padding: var(--sp-1);
    display: flex;
    flex-direction: column;
    box-shadow: var(--shadow-lg);
  }
  .user-menu-panel .btn {
    width: 100%;
    justify-content: flex-start;
  }
</style>
