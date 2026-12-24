<script lang="ts">
  import { onMount } from 'svelte';
  import { api, type JiraSnapshot } from '$lib/api';

  let { teamID, selectedIDs = $bindable() }: { teamID: string; selectedIDs: string[] } = $props();

  let snapshots = $state<JiraSnapshot[]>([]);
  let loading = $state(true);
  let error = $state('');

  // Snapshots sharing dates would count the same worklogs more than once.
  const overlapping = $derived.by(() => {
    const picked = snapshots.filter((s) => selectedIDs.includes(s.id));
    return picked.some((a, i) =>
      picked.slice(i + 1).some((b) => a.all_worklogs || b.all_worklogs || (a.start_date <= b.end_date && b.start_date <= a.end_date))
    );
  });

  onMount(async () => {
    try {
      snapshots = await api.jira.listSnapshots(teamID);
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  });
</script>

{#if loading}
  <div class="flex items-center gap-3"><span class="spinner"></span><span class="text-muted">Loading…</span></div>
{:else if error}
  <p style="color:var(--c-danger);font-size:13px;">⚠️ {error}</p>
{:else}
  {#each snapshots as s (s.id)}
    <label class="flex items-center gap-3" style="font-size:14px;">
      <input type="checkbox" value={s.id} bind:group={selectedIDs} />
      <span class="grow font-semibold">{s.name}</span>
      <span class="text-muted" style="font-size:12px;">{s.all_worklogs ? 'All worklogs' : `${s.start_date} → ${s.end_date}`}</span>
    </label>
  {:else}
    <p class="text-muted" style="font-size:12px;">No snapshots yet for this team.</p>
  {/each}
  {#if overlapping}
    <p style="font-size:12px;color:var(--c-warning);">The selected snapshots cover overlapping dates, so some hours may be counted twice.</p>
  {/if}
{/if}
