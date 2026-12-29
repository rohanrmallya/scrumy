<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { api } from '$lib/api';
  import { checkUser } from '$lib/auth';
  import { goto } from '$app/navigation';

  let username = $state('');
  let password = $state('');
  let error = $state('');
  let loading = $state(false);

  async function handleSubmit(e: Event) {
    e.preventDefault();
    loading = true;
    error = '';
    try {
      await api.auth.login({ username, password });
      await checkUser();
      goto('/');
    } catch (err: any) {
      error = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head>
  <title>Log in – Scrumy</title>
</svelte:head>

<div class="auth-page fade-in">
  <h1>Log in to Scrumy</h1>
  <form onsubmit={handleSubmit}>
    <div class="form-group">
      <label for="username" class="label">Username</label>
      <input type="text" id="username" bind:value={username} class="input" required autocomplete="username" />
    </div>
    <div class="form-group">
      <label for="password" class="label">Password</label>
      <input type="password" id="password" bind:value={password} class="input" required autocomplete="current-password" />
    </div>
    {#if error}<Alert>{error}</Alert>{/if}
    <button type="submit" class="btn btn-primary w-full" disabled={loading}>{loading ? 'Logging in…' : 'Log in'}</button>
  </form>
  <p class="foot">No account yet? <a href="/register" class="link">Register</a></p>
</div>
