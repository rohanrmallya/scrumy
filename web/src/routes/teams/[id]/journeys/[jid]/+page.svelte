<script lang="ts">
  import { page } from '$app/stores';
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type SavedJourney } from '$lib/api';
  import JourneyResults from '$lib/components/JourneyResults.svelte';

  const teamID = $derived($page.params.id!);
  const journeyID = $derived($page.params.jid!);

  let saved = $state<SavedJourney | null>(null);
  let jiraURL = $state('');
  let loading = $state(true);
  let refreshing = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      const [journey, team] = await Promise.all([api.jira.getJourney(teamID, journeyID), api.teams.get(teamID)]);
      saved = journey;
      jiraURL = team.jira_url ?? '';
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });

  async function refresh() {
    refreshing = true;
    error = '';
    try {
      saved = await api.jira.refreshJourney(teamID, journeyID);
    } catch (e: any) {
      error = `Refresh failed: ${e.message}`;
    } finally {
      refreshing = false;
    }
  }

  async function remove() {
    if (!confirm('Delete this saved journey?')) return;
    try {
      await api.jira.deleteJourney(teamID, journeyID);
      goto(`/teams/${teamID}`);
    } catch (e: any) {
      error = e.message;
    }
  }

  const formatTime = (iso: string) => new Date(iso).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' });
</script>

<svelte:head>
  <title>{saved?.name ?? 'User Journey'} – Scrumy</title>
</svelte:head>

<div class="page-content fade-in">
  <a href="/teams/{teamID}" class="text-sm text-muted">← Back to team</a>

  {#if error}
    <p class="text-sm" style="color:var(--c-danger); margin-top:12px;" role="alert">⚠️ {error}</p>
  {/if}

  {#if loading}
    <p class="text-sm text-muted" style="margin-top:12px;">Loading…</p>
  {:else if saved?.data}
    <div class="flex justify-between items-center" style="flex-wrap:wrap; gap:12px; margin:12px 0 20px;">
      <div>
        <h1 class="text-xl font-bold">{saved.name}</h1>
        <p class="text-sm text-muted">{saved.subject_name} · {saved.start_date} to {saved.end_date}</p>
        <p class="text-xs text-muted">
          Saved by {saved.created_by_name || 'a removed user'} · Data as of {formatTime(saved.refreshed_at)}
        </p>
      </div>
      <div class="flex gap-2">
        <button class="btn btn-primary btn-sm" onclick={refresh} disabled={refreshing}>
          {refreshing ? 'Refreshing…' : '🔄 Refresh from Jira'}
        </button>
        {#if saved.can_delete}
          <button class="btn btn-danger btn-sm" onclick={remove}>Delete</button>
        {/if}
      </div>
    </div>

    <div class="card">
      <div class="card-body">
        <JourneyResults journey={saved.data} {jiraURL} />
      </div>
    </div>
  {/if}
</div>
