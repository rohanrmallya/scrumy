<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Avatar from '$lib/components/Avatar.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import Modal from '$lib/components/Modal.svelte';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type Team } from '$lib/api';
  import { user } from '$lib/auth';

  let teams = $state<Team[]>([]);
  let loading = $state(true);
  let creating = $state(false);
  let newTeamName = $state('');
  let showCreate = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      teams = await api.teams.list();
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  async function createTeam() {
    if (!newTeamName.trim()) return;
    creating = true;
    try {
      const team = await api.teams.create(newTeamName.trim());
      goto(`/teams/${team.id}`);
    } catch (e: any) {
      error = e.message;
      creating = false;
    }
  }

  function closeCreate() {
    showCreate = false;
    error = '';
    newTeamName = '';
  }

  function formatDate(iso: string) {
    try {
      return new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
    } catch { return ''; }
  }

  let refreshingAll = $state(false);
  let adminNotice = $state('');

  async function handleRefreshAllSnapshots() {
    if (!confirm('Refresh snapshots across all projects now?')) return;
    refreshingAll = true;
    adminNotice = '';
    error = '';
    try {
      const res = await api.admin.refreshAllSnapshots();
      adminNotice = `Refreshed snapshots across all projects: ${res.refreshed} refreshed, ${res.skipped} skipped, ${res.failed} failed out of ${res.total} snapshots.`;
    } catch (e: any) {
      error = `Bulk refresh failed: ${e.message}`;
    } finally {
      refreshingAll = false;
    }
  }
</script>

<svelte:head>
  <title>Teams – Scrumy</title>
</svelte:head>

<div class="page-content narrow fade-in">
  <div class="page-header">
    <div>
      <h1 class="text-2xl font-semibold">Teams</h1>
      <p>{$user ? 'Capacity, snapshots and sprint reviews for every team.' : 'Browse teams, or log in to create your own.'}</p>
    </div>
    <div class="flex gap-2 wrap">
      {#if $user?.role === 'admin'}
        <button class="btn btn-secondary" onclick={handleRefreshAllSnapshots} disabled={refreshingAll}>
          {#if refreshingAll}<span class="spinner"></span> Refreshing…{:else}<Icon name="refresh" /> Refresh all snapshots{/if}
        </button>
        <a href="/admin/users" class="btn btn-secondary">Admin console</a>
      {/if}
      {#if $user}
        <button class="btn btn-primary" onclick={() => (showCreate = true)}><Icon name="plus" /> New team</button>
      {/if}
    </div>
  </div>

  <div class="stack">
    {#if adminNotice}<Alert tone="success" ondismiss={() => (adminNotice = '')}>{adminNotice}</Alert>{/if}
    {#if error}<Alert ondismiss={() => (error = '')}>{error}</Alert>{/if}

    <div class="card clip">
      {#if loading}
        {#each [1, 2, 3] as _}
          <div class="row"><span class="avatar skeleton"></span><span class="skeleton line"></span></div>
        {/each}
      {:else if teams.length === 0}
        <div class="empty-state">
          <p>No teams yet.</p>
          {#if $user}
            <button class="btn btn-primary btn-sm" onclick={() => (showCreate = true)}>Create the first team</button>
          {/if}
        </div>
      {:else}
        {#each teams as team (team.id)}
          <a href="/teams/{team.id}" class="row team">
            <Avatar name={team.name} />
            <div class="row-main">
              <span class="row-title">{team.name} {#if team.is_admin}<span class="badge">Owner</span>{/if}</span>
              <span class="row-meta num">
                <span>{team.capacity_plan_count ?? 0} capacity plan{team.capacity_plan_count === 1 ? '' : 's'}</span>
                <span>{team.presentation_count ?? 0} presentation{team.presentation_count === 1 ? '' : 's'}</span>
              </span>
            </div>
            <span class="text-xs text-faint updated">Updated {formatDate(team.updated_at)}</span>
            <span class="text-faint"><Icon name="chevron-right" /></span>
          </a>
        {/each}
      {/if}
    </div>
  </div>
</div>

{#if showCreate}
  <Modal title="New team" width={420} onclose={closeCreate}>
    <form id="new-team" class="form-group" onsubmit={(e) => { e.preventDefault(); createTeam(); }}>
      <label class="label" for="new-team-name">Team name</label>
      <!-- svelte-ignore a11y_autofocus -->
      <input id="new-team-name" class="input" bind:value={newTeamName} placeholder="e.g. Phoenix" autofocus />
      {#if error}<Alert>{error}</Alert>{/if}
    </form>
    {#snippet footer()}
      <button type="button" class="btn btn-secondary" onclick={closeCreate}>Cancel</button>
      <button type="submit" form="new-team" class="btn btn-primary" disabled={creating || !newTeamName.trim()}>
        {creating ? 'Creating…' : 'Create team'}
      </button>
    {/snippet}
  </Modal>
{/if}

<style>
  .team { padding-top: var(--sp-4); padding-bottom: var(--sp-4); }
  .skeleton { background: var(--c-surface-2); animation: pulse 1.4s ease infinite; }
  .line { width: 180px; height: 12px; margin: 14px 0; border-radius: 4px; }
  @keyframes pulse { 50% { opacity: 0.5; } }
  @media (max-width: 560px) { .updated { display: none; } }
</style>
