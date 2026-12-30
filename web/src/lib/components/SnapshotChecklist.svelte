<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { onMount } from 'svelte';
  import { api, type JiraSnapshot } from '$lib/api';

  let { teamID, selectedIDs = $bindable() }: { teamID: string; selectedIDs: string[] } = $props();

  const PAGE_SIZE = 8;

  let snapshots = $state<JiraSnapshot[]>([]);
  let visibleCount = $state(PAGE_SIZE);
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
      // Coming back to the list must not hide anything already ticked.
      const lastPicked = snapshots.findLastIndex((s) => selectedIDs.includes(s.id));
      visibleCount = Math.max(PAGE_SIZE, lastPicked + 1);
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
  <Alert>{error}</Alert>
{:else}
  {#each snapshots.slice(0, visibleCount) as s (s.id)}
    <label class="check gap-3">
      <input type="checkbox" value={s.id} bind:group={selectedIDs} />
      <span class="grow font-medium">{s.name}</span>
      <span class="text-muted" style="font-size:12px;">{s.all_worklogs ? 'All worklogs' : `${s.start_date} → ${s.end_date}`}</span>
    </label>
  {:else}
    <p class="text-muted" style="font-size:12px;">No snapshots yet for this team.</p>
  {/each}
  {#if snapshots.length > visibleCount}
    <button type="button" class="btn btn-secondary btn-sm" onclick={() => (visibleCount += PAGE_SIZE)}>See more…</button>
  {/if}
  {#if overlapping}
    <p class="text-xs text-warning">The selected snapshots cover overlapping dates, so some hours may be counted twice.</p>
  {/if}
{/if}
