<script lang="ts">
  import { api, type Forecast, type Sprint } from '$lib/api';
  import { dailyRefresh, snapshotsByID } from '$lib/forecast';
  import { formatDay } from '$lib/format';

  // The snapshot that records what a sprint delivered: create, link or unlink it.
  let { teamID, cpID, sprint, forecast, jiraConfigured, onchange, onerror }: {
    teamID: string;
    cpID: string;
    sprint: Sprint;
    forecast: Forecast;
    jiraConfigured: boolean;
    onchange: () => Promise<void>;
    onerror: (message: string) => void;
  } = $props();

  let busy = $state(false);
  const snapshot = $derived(snapshotsByID(forecast).get(sprint.snapshot_id));
  const datesDiffer = $derived(!!snapshot && (snapshot.start_date !== sprint.start_date || snapshot.end_date !== sprint.end_date));
  const started = $derived(new Date().toLocaleDateString('en-CA') >= sprint.start_date);

  async function run(action: () => Promise<unknown>) {
    busy = true;
    onerror('');
    try {
      await action();
      await onchange();
    } catch (e: any) {
      onerror(e.message);
    } finally {
      busy = false;
    }
  }

  const create = () => run(() => api.capacity.createSnapshot(teamID, cpID, sprint.id, dailyRefresh()));
  const link = (id: string) => run(() => api.capacity.linkSnapshot(teamID, cpID, sprint.id, id));
  const matchDates = () =>
    run(() => api.jira.updateSnapshot(teamID, snapshot!.id, { name: snapshot!.name, start_date: sprint.start_date, end_date: sprint.end_date }));
</script>

<div class="sprint-snapshot num">
  {#if snapshot}
    <span class="text-muted">Snapshot</span>
    <a class="link" href="/teams/{teamID}/snapshots/{snapshot.id}">{snapshot.name}</a>
    {#if started && snapshot.data_state !== 'none'}
      <span class="text-muted">
        {snapshot.stats.delivered_sp} SP delivered · {snapshot.stats.spillover_sp} SP {snapshot.data_state === 'complete' ? 'spilled over' : 'open'}
      </span>
    {/if}
    {#if datesDiffer}
      <span class="text-warning">Covers {formatDay(snapshot.start_date)} – {formatDay(snapshot.end_date)}</span>
      <button type="button" class="btn btn-secondary btn-xs" onclick={matchDates} disabled={busy}>Use sprint dates</button>
    {/if}
    <button type="button" class="btn btn-ghost btn-xs" onclick={() => link('')} disabled={busy}>Unlink</button>
  {:else}
    <span class="text-muted">No snapshot.</span>
    {#if jiraConfigured}
      <button type="button" class="btn btn-secondary btn-xs" onclick={create} disabled={busy}>
        {busy ? 'Working…' : 'Create with daily refresh'}
      </button>
    {/if}
    {#if forecast.snapshots.length > 0}
      <select
        class="input input-sm"
        style="width:auto;"
        aria-label="Link an existing snapshot to {sprint.name}"
        disabled={busy}
        onchange={(e) => link(e.currentTarget.value)}
      >
        <option value="">Link an existing one…</option>
        {#each forecast.snapshots as s (s.id)}
          <option value={s.id}>{s.name} ({formatDay(s.start_date)} – {formatDay(s.end_date)})</option>
        {/each}
      </select>
    {:else if !jiraConfigured}
      <span class="text-faint">Connect Jira in the team's settings to create one.</span>
    {/if}
  {/if}
</div>

<style>
  .sprint-snapshot { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; padding: 10px 20px 0; font-size: 13px; }
</style>
