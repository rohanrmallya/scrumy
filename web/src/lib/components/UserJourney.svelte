<script lang="ts">
  import { onMount } from 'svelte';
  import { goto } from '$app/navigation';
  import { api, type JourneyRequest, type SavedJourney, type TeamMate, type UserJourney } from '$lib/api';
  import JourneyResults from './JourneyResults.svelte';

  let { teamID, jiraURL = '', isAdmin = false, mates = [] }:
    { teamID: string; jiraURL?: string; isAdmin?: boolean; mates?: TeamMate[] } = $props();

  const isoDate = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
  const today = new Date();

  let mateID = $state(''); // empty means yourself
  let startDate = $state(isoDate(new Date(today.getFullYear(), today.getMonth() - 3, today.getDate())));
  let endDate = $state(isoDate(today));
  let journey = $state<UserJourney | null>(null);
  // What the preview on screen was generated with, so Save stores that and not later edits.
  let previewed = $state<(JourneyRequest & { person: string }) | null>(null);
  let name = $state('');
  let saved = $state<SavedJourney[]>([]);
  let loading = $state(false);
  let saving = $state(false);
  let error = $state('');

  onMount(async () => {
    try {
      saved = await api.jira.listJourneys(teamID);
    } catch (e: any) {
      error = e.message;
    }
  });

  const latestEnd = $derived.by(() => {
    if (!startDate) return '';
    const d = new Date(`${startDate}T00:00:00`);
    d.setFullYear(d.getFullYear() + 1);
    return isoDate(d);
  });
  const rangeError = $derived(
    !startDate || !endDate ? 'Pick both dates'
      : endDate < startDate ? 'End date is before start date'
      : endDate > latestEnd ? 'Dates can be at most 1 year apart'
      : ''
  );

  async function generate() {
    if (rangeError) return;
    loading = true;
    error = '';
    journey = null;
    previewed = null;
    const request = { mate_id: mateID, start_date: startDate, end_date: endDate };
    const person = mates.find((m) => m.id === mateID)?.name ?? 'Me';
    try {
      journey = await api.jira.userJourney(teamID, request);
      previewed = { ...request, person };
      name = '';
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  async function save() {
    if (!previewed) return;
    saving = true;
    error = '';
    const { person, ...request } = previewed;
    try {
      const result = await api.jira.saveJourney(teamID, { ...request, name });
      goto(`/teams/${teamID}/journeys/${result.id}`);
    } catch (e: any) {
      error = e.message;
      saving = false;
    }
  }
</script>

<div class="card" style="margin-top:20px;">
  <div class="card-header">
    <div class="flex items-center gap-2">
      <span style="font-size:18px;">🧭</span>
      <h2 class="font-semibold" style="font-size:16px;">User Journey</h2>
      <span class="badge badge-default">Only the person and team admins</span>
    </div>
  </div>

  <div class="card-body" style="display:flex; flex-direction:column; gap:16px;">
    <p class="text-sm text-muted">
      Work {isAdmin ? 'a person' : 'you'} logged time on, plus assigned work that moved to Done, between two dates (up to 1 year apart).
    </p>

    <form class="controls" onsubmit={(e) => { e.preventDefault(); generate(); }}>
      {#if isAdmin}
        <div class="form-group">
          <label class="label" for="journey-person">Person</label>
          <select id="journey-person" class="input" bind:value={mateID}>
            <option value="">Myself</option>
            {#each mates as mate (mate.id)}
              <option value={mate.id}>{mate.name}</option>
            {/each}
          </select>
        </div>
      {/if}
      <div class="form-group">
        <label class="label" for="journey-start">From</label>
        <input id="journey-start" class="input" type="date" bind:value={startDate} />
      </div>
      <div class="form-group">
        <label class="label" for="journey-end">To</label>
        <input id="journey-end" class="input" type="date" bind:value={endDate} min={startDate} max={latestEnd} />
      </div>
      <button class="btn btn-primary" type="submit" disabled={loading || !!rangeError}>
        {loading ? 'Fetching from Jira…' : 'Generate'}
      </button>
    </form>

    {#if rangeError}<p class="text-sm" style="color:var(--c-danger);">{rangeError}</p>{/if}
    {#if error}<p class="text-sm" style="color:var(--c-danger);" role="alert">⚠️ {error}</p>{/if}

    {#if journey && previewed}
      <form class="controls" onsubmit={(e) => { e.preventDefault(); save(); }}>
        <div class="form-group" style="flex:1; min-width:220px;">
          <label class="label" for="journey-name">Save this journey of {previewed.person === 'Me' ? 'yours' : previewed.person}</label>
          <input id="journey-name" class="input" bind:value={name} placeholder="Name (optional)" />
        </div>
        <button class="btn btn-secondary" type="submit" disabled={saving}>{saving ? 'Saving…' : 'Save'}</button>
      </form>

      {#key journey}
        <JourneyResults {journey} {jiraURL} />
      {/key}
    {/if}

    {#if saved.length > 0}
      <div>
        <h3 class="font-semibold text-sm" style="margin-bottom:6px;">Saved journeys</h3>
        {#each saved as item (item.id)}
          <a class="saved" href="/teams/{teamID}/journeys/{item.id}">
            <span class="font-medium text-sm">{item.name}</span>
            <span class="text-xs text-muted">{item.subject_name} · {item.start_date} to {item.end_date}</span>
          </a>
        {/each}
      </div>
    {/if}
  </div>
</div>

<style>
  .controls {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: var(--sp-3);
  }
  .saved {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: var(--sp-2);
    padding: var(--sp-3) 0;
    border-bottom: 1px solid var(--c-border);
  }
  .saved:hover {
    background: var(--c-bg);
  }
</style>
