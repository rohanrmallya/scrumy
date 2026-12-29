<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import SearchInput from '$lib/components/SearchInput.svelte';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { api, type Presentation, type Team } from '$lib/api';

  const teamID = $derived($page.params.id as string);

  let team = $state<Team | null>(null);
  let presentations = $state<Presentation[]>([]);
  let loading = $state(true);
  let error = $state('');

  // Filters State
  let searchQuery = $state('');
  let typeFilter = $state('');
  let statusFilter = $state('');

  async function loadData() {
    loading = true;
    error = '';
    try {
      const [p, pr] = await Promise.all([
        api.teams.get(teamID),
        api.presentations.list(teamID)
      ]);
      team = p;
      presentations = pr;
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  onMount(loadData);

  // Derived filtered presentations list
  const filteredPresentations = $derived.by(() => {
    return presentations.filter(pres => {
      if (searchQuery.trim()) {
        const query = searchQuery.trim().toLowerCase();
        const titleMatch = pres.title?.toLowerCase().includes(query);
        const sprintMatch = pres.sprint_name?.toLowerCase().includes(query);
        if (!titleMatch && !sprintMatch) return false;
      }
      if (typeFilter) {
        if (pres.type !== typeFilter) return false;
      }
      if (statusFilter) {
        if (pres.status !== statusFilter) return false;
      }
      return true;
    });
  });

  async function deletePres(presID: string) {
    if (!confirm('Are you sure you want to delete this presentation?')) return;
    try {
      await api.presentations.delete(teamID, presID);
      presentations = presentations.filter(p => p.id !== presID);
    } catch (e: any) {
      alert(`Failed to delete presentation: ${e.message}`);
    }
  }

  function clearFilters() {
    searchQuery = '';
    typeFilter = '';
    statusFilter = '';
  }

  function formatRelDate(iso: string) {
    try {
      if (!iso) return '';
      const d = new Date(iso);
      const now = new Date();
      const diff = Math.floor((now.getTime() - d.getTime()) / 86400000);
      if (diff === 0) return 'today';
      if (diff === 1) return 'yesterday';
      if (diff < 7) return `${diff} days ago`;
      return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
    } catch { return ''; }
  }
</script>

<svelte:head>
  <title>Presentations – Scrumy</title>
</svelte:head>

<div class="page-content narrow fade-in">
  {#if loading}
    <div class="loading"><span class="spinner"></span> Loading presentations…</div>
  {:else if error}
    <Alert>{error}</Alert>
  {:else if team}
    <a href="/teams/{teamID}" class="back-link"><Icon name="arrow-left" size={14} /> {team.name}</a>
    <div class="page-header">
      <div>
        <h1 class="text-2xl font-semibold">Presentations</h1>
        <p>Sprint kickoffs and retros, ready to present.</p>
      </div>
      {#if team.is_admin}
        <div class="flex gap-2">
          <a href="/teams/{teamID}/presentations/new?type=intro" class="btn btn-secondary"><Icon name="plus" /> Intro</a>
          <a href="/teams/{teamID}/presentations/new?type=retro" class="btn btn-secondary"><Icon name="plus" /> Retro</a>
        </div>
      {/if}
    </div>

    <div class="filters">
      <SearchInput bind:value={searchQuery} placeholder="Search by title or sprint" />
      <select class="input" aria-label="Type" bind:value={typeFilter}>
        <option value="">Any type</option>
        <option value="intro">Sprint intro</option>
        <option value="retro">Sprint retro</option>
      </select>
      <select class="input" aria-label="Status" bind:value={statusFilter}>
        <option value="">Any status</option>
        <option value="draft">Draft</option>
        <option value="published">Published</option>
      </select>
    </div>

    <div class="card clip">
      {#each filteredPresentations as pres (pres.id)}
        {@const published = pres.status === 'published'}
        <div class="row">
          <div class="row-main">
            {#if published}
              <a class="row-title" href="/teams/{teamID}/presentations/{pres.id}/view">{pres.title}</a>
            {:else if team.is_admin}
              <a class="row-title" href="/teams/{teamID}/presentations/{pres.id}/edit">{pres.title}</a>
            {:else}
              <span class="row-title">{pres.title}</span>
            {/if}
            <div class="row-meta">
              <span class="badge {pres.type === 'intro' ? 'badge-primary' : 'badge-purple'}">{pres.type === 'intro' ? 'Intro' : 'Retro'}</span>
              <span class="cap">{pres.status}</span>
              {#if pres.sprint_name}<span>{pres.sprint_name}</span>{/if}
              <span>Updated {formatRelDate(pres.updated_at)}</span>
            </div>
          </div>
          <div class="row-actions">
            {#if published}
              <a href="/teams/{teamID}/presentations/{pres.id}/view" class="btn btn-secondary btn-sm" style="margin-right:6px;"><Icon name="play" size={13} /> Present</a>
            {/if}
            {#if team.is_admin}
              <a class="btn-icon" href="/teams/{teamID}/presentations/{pres.id}/edit" aria-label="Edit {pres.title}" title="Edit"><Icon name="pencil" /></a>
              <button class="btn-icon danger" onclick={() => deletePres(pres.id)} aria-label="Delete {pres.title}" title="Delete"><Icon name="trash" /></button>
            {/if}
          </div>
        </div>
      {:else}
        <div class="empty-state">
          {#if searchQuery || typeFilter || statusFilter}
            <p>No presentations match these filters.</p>
            <button class="btn btn-secondary btn-sm" onclick={clearFilters}>Clear filters</button>
          {:else}
            <p>No presentations yet.</p>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
