<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { api } from '$lib/api';
  import { user } from '$lib/auth';

  let currentPassword = $state('');
  let newPassword = $state('');
  let confirmPassword = $state('');
  let error = $state('');
  let success = $state('');
  let loading = $state(false);

  async function handleSubmit(e: Event) {
    e.preventDefault();
    error = '';
    success = '';
    if (newPassword !== confirmPassword) {
      error = 'New passwords do not match';
      return;
    }
    if (newPassword.length < 4) {
      error = 'New password must be at least 4 characters';
      return;
    }
    loading = true;
    try {
      await api.auth.changePassword({ current_password: currentPassword, new_password: newPassword });
      success = 'Password changed successfully';
      currentPassword = '';
      newPassword = '';
      confirmPassword = '';
    } catch (err: any) {
      error = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<svelte:head>
  <title>Change password – Scrumy</title>
</svelte:head>

<div class="auth-page fade-in">
  <h1>Change password</h1>
  {#if !$user}
    <p class="text-muted">Please <a href="/login" class="link">log in</a> to change your password.</p>
  {:else}
  <form onsubmit={handleSubmit}>
    <div class="form-group">
      <label for="current" class="label">Current password</label>
      <input type="password" id="current" bind:value={currentPassword} class="input" required autocomplete="current-password" />
    </div>
    <div class="form-group">
      <label for="new" class="label">New password</label>
      <input type="password" id="new" bind:value={newPassword} class="input" required autocomplete="new-password" />
    </div>
    <div class="form-group">
      <label for="confirm" class="label">Confirm new password</label>
      <input type="password" id="confirm" bind:value={confirmPassword} class="input" required autocomplete="new-password" />
    </div>
    {#if error}<Alert>{error}</Alert>{/if}
    {#if success}<Alert tone="success">{success}</Alert>{/if}
    <button type="submit" class="btn btn-primary w-full" disabled={loading}>{loading ? 'Updating…' : 'Update password'}</button>
  </form>
  {/if}
  <p class="foot"><a href="/" class="link">Back to teams</a></p>
</div>
