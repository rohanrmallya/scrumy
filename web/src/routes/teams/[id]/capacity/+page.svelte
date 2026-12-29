<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Icon from '$lib/components/Icon.svelte';
  import SearchInput from '$lib/components/SearchInput.svelte';
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { api, type CapacityPlan, type Team } from '$lib/api';

  const teamID = $derived($page.params.id as string);

  let team = $state<Team | null>(null);
  let capacityPlans = $state<CapacityPlan[]>([]);
  let loading = $state(true);
  let error = $state('');

  // Filters State
  let searchQuery = $state('');
  let statusFilter = $state('');

  async function loadData() {
    loading = true;
    error = '';
    try {
      const [p, c] = await Promise.all([
        api.teams.get(teamID),
        api.capacity.list(teamID)
      ]);
      team = p;
      capacityPlans = c;
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  onMount(loadData);

  // Derived filtered capacity teams
  const filteredPlans = $derived.by(() => {
    return capacityPlans.filter(cp => {
      if (searchQuery.trim()) {
        const query = searchQuery.trim().toLowerCase();
        if (!cp.name.toLowerCase().includes(query)) return false;
      }
      if (statusFilter) {
        if (cp.status !== statusFilter) return false;
      }
      return true;
    });
  });

  async function deleteCapacity(cpID: string) {
    if (!confirm('Are you sure you want to delete this capacity team?')) return;
    try {
      await api.capacity.delete(teamID, cpID);
      capacityPlans = capacityPlans.filter(cp => cp.id !== cpID);
    } catch (e: any) {
      alert(`Failed to delete capacity team: ${e.message}`);
    }
  }

  function clearFilters() {
    searchQuery = '';
    statusFilter = '';
  }

  function statusBadge(s: string) {
    if (s === 'active') return 'badge-success';
    if (s === 'archived') return '';
    return 'badge-warning';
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
  <title>Capacity Plans – Scrumy</title>
</svelte:head>

<div class="page-content narrow fade-in">
  {#if loading}
    <div class="loading"><span class="spinner"></span> Loading capacity plans…</div>
  {:else if error}
    <Alert>{error}</Alert>
  {:else if team}
    <a href="/teams/{teamID}" class="back-link"><Icon name="arrow-left" size={14} /> {team.name}</a>
    <div class="page-header">
      <div>
        <h1 class="text-2xl font-semibold">Capacity plans</h1>
        <p>How many story points each sprint can hold.</p>
      </div>
      {#if team.is_admin}
        <a href="/teams/{teamID}/capacity/new" class="btn btn-primary"><Icon name="plus" /> New plan</a>
      {/if}
    </div>

    <div class="filters">
      <SearchInput bind:value={searchQuery} placeholder="Search plans" />
      <select class="input" aria-label="Status" bind:value={statusFilter}>
        <option value="">Any status</option>
        <option value="active">Active</option>
        <option value="archived">Archived</option>
        <option value="draft">Draft</option>
      </select>
    </div>

    <div class="card clip">
      {#each filteredPlans as cp (cp.id)}
        <div class="row">
          <div class="row-main">
            <a class="row-title" href="/teams/{teamID}/capacity/{cp.id}">{cp.name}</a>
            <div class="row-meta">
              <span class="badge cap {statusBadge(cp.status)}">{cp.status}</span>
              <span>Updated {formatRelDate(cp.updated_at)}</span>
            </div>
          </div>
          {#if team.is_admin}
            <button class="btn-icon danger" onclick={() => deleteCapacity(cp.id)} aria-label="Delete {cp.name}" title="Delete"><Icon name="trash" /></button>
          {/if}
        </div>
      {:else}
        <div class="empty-state">
          {#if searchQuery || statusFilter}
            <p>No plans match these filters.</p>
            <button class="btn btn-secondary btn-sm" onclick={clearFilters}>Clear filters</button>
          {:else}
            <p>No capacity plans yet.</p>
          {/if}
        </div>
      {/each}
    </div>
  {/if}
</div>
