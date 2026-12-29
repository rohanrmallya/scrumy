<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { api } from '$lib/api';
  import { goto } from '$app/navigation';

  let username = $state('');
  let password = $state('');
  let confirmPassword = $state('');
  let error = $state('');
  let loading = $state(false);

  async function handleSubmit(e: Event) {
    e.preventDefault();
    if (password !== confirmPassword) {
      error = 'Passwords do not match';
      return;
    }
    loading = true;
    error = '';
    try {
      await api.auth.register({ username, password });
      goto('/login');
    } catch (err: any) {
      error = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head>
  <title>Register – Scrumy</title>
</svelte:head>

<div class="auth-page fade-in">
  <h1>Create your account</h1>
  <form onsubmit={handleSubmit}>
    <div class="form-group">
      <label for="username" class="label">Username</label>
      <input type="text" id="username" bind:value={username} class="input" required autocomplete="username" />
    </div>
    <div class="form-group">
      <label for="password" class="label">Password</label>
      <input type="password" id="password" bind:value={password} class="input" required autocomplete="new-password" />
    </div>
    <div class="form-group">
      <label for="confirmPassword" class="label">Confirm password</label>
      <input type="password" id="confirmPassword" bind:value={confirmPassword} class="input" required autocomplete="new-password" />
    </div>
    {#if error}<Alert>{error}</Alert>{/if}
    <button type="submit" class="btn btn-primary w-full" disabled={loading}>{loading ? 'Creating account…' : 'Register'}</button>
  </form>
  <p class="foot">Already registered? <a href="/login" class="link">Log in</a></p>
</div>
