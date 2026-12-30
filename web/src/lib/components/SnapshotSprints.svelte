<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type Forecast } from '$lib/api';
  import { formatDay } from '$lib/format';

  // The other side of the link: which capacity plan sprints a snapshot belongs to.
  let { teamID, snapshotID, canEdit }: { teamID: string; snapshotID: string; canEdit: boolean } = $props();

  let forecast = $state<Forecast | null>(null);
  let error = $state('');
  let busy = $state(false);

  const linked = $derived(forecast?.sprints.filter((s) => s.snapshot_id === snapshotID) ?? []);
  const free = $derived(forecast?.sprints.filter((s) => s.snapshot_id !== snapshotID) ?? []);

  async function load() {
    forecast = await api.capacity.forecast(teamID);
  }

  async function setLink(cpID: string, sprintID: string, id: string) {
    busy = true;
    error = '';
    try {
      await api.capacity.linkSnapshot(teamID, cpID, sprintID, id);
      await load();
    } catch (e: any) {
      error = e.message;
    } finally {
      busy = false;
    }
  }

  function add(select: HTMLSelectElement) {
    const sprint = free.find((s) => s.sprint_id === select.value);
    select.value = '';
    if (sprint) setLink(sprint.plan_id, sprint.sprint_id, snapshotID);
  }

  onMount(() => {
    load().catch((e) => (error = e.message));
  });
</script>

{#if forecast && (linked.length > 0 || (canEdit && free.length > 0))}
  <div class="sprints">
    <span class="text-muted">{linked.length ? 'Sprint' : 'Not linked to a sprint.'}</span>
    {#each linked as s (s.sprint_id)}
      <span class="linked">
        <a class="link" href="/teams/{teamID}/capacity/{s.plan_id}">{s.sprint_name}</a>
        <span class="text-faint">{s.plan_name}, target {s.target_sp} SP</span>
        {#if canEdit}
          <button type="button" class="btn btn-ghost btn-xs" onclick={() => setLink(s.plan_id, s.sprint_id, '')} disabled={busy}>Unlink</button>
        {/if}
      </span>
    {/each}
    {#if canEdit && linked.length === 0 && free.length > 0}
      <select class="input input-sm" style="width:auto;" aria-label="Link a sprint" disabled={busy} onchange={(e) => add(e.currentTarget)}>
        <option value="">Link a sprint…</option>
        {#each free as s (s.sprint_id)}
          <option value={s.sprint_id}>{s.sprint_name} · {s.plan_name} ({formatDay(s.start_date)} – {formatDay(s.end_date)})</option>
        {/each}
      </select>
    {/if}
  </div>
{/if}
{#if error}<p class="text-sm text-danger" style="margin-bottom:8px;">{error}</p>{/if}

<style>
  .sprints { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin-bottom: 12px; font-size: 13px; }
  .linked { display: inline-flex; align-items: center; gap: 6px; }
</style>
