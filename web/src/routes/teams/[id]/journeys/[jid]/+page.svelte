<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import Icon from '$lib/components/Icon.svelte';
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

  // A null note removes the highlight.
  async function highlight(key: string, note: string | null) {
    error = '';
    try {
      saved = note === null
        ? await api.jira.deleteHighlight(teamID, journeyID, key)
        : await api.jira.saveHighlight(teamID, journeyID, key, note);
    } catch (e: any) {
      error = `Highlight not saved: ${e.message}`;
      throw e;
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
  <a href="/teams/{teamID}" class="back-link"><Icon name="arrow-left" size={14} /> Back to team</a>

  {#if error}
    <Alert>{error}</Alert>
  {/if}

  {#if loading}
    <div class="loading"><span class="spinner"></span> Loading…</div>
  {:else if saved?.data}
    <div class="page-header">
      <div>
        <h1 class="text-2xl font-semibold">{saved.name}</h1>
        <p>{saved.subject_name} · {saved.start_date} to {saved.end_date}</p>
        <p class="text-xs text-muted">
          Saved by {saved.created_by_name || 'a removed user'} · Data as of {formatTime(saved.refreshed_at)}
        </p>
      </div>
      <div class="flex gap-2">
        <button class="btn btn-primary" onclick={refresh} disabled={refreshing}>
          <Icon name="refresh" size={14} /> {refreshing ? 'Refreshing…' : 'Refresh from Jira'}
        </button>
        {#if saved.can_delete}
          <button class="btn btn-danger" onclick={remove}>Delete</button>
        {/if}
      </div>
    </div>

    <div class="card">
      <div class="card-body">
        <JourneyResults
          journey={saved.data}
          {jiraURL}
          highlights={saved.highlights ?? {}}
          onHighlight={saved.can_highlight ? highlight : undefined}
        />
      </div>
    </div>
  {/if}
</div>
