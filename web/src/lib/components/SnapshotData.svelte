<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { api, type PreviousData } from '$lib/api';
  import { sprintFigures } from '$lib/forecast';
  import { aggregateSnapshots } from '$lib/snapshots';
  import Modal from './Modal.svelte';
  import SnapshotChecklist from './SnapshotChecklist.svelte';

  let { teamID, data = $bindable() }: { teamID: string; data: PreviousData } = $props();

  let open = $state(false);
  let loading = $state(false);
  let error = $state('');
  let selectedIDs = $state<string[]>([]);

  function openPicker() {
    selectedIDs = [];
    error = '';
    open = true;
  }

  async function importData() {
    loading = true;
    error = '';
    try {
      const full = await Promise.all(selectedIDs.map((id) => api.jira.getSnapshot(teamID, id)));
      const total = aggregateSnapshots(full);
      const figures = sprintFigures(await api.capacity.forecast(teamID), selectedIDs);
      const delivered = figures?.delivered_sp ?? total.story_points;
      // Planned points come from linked sprints. Without them, and for epics, keep what was entered.
      data = {
        ...data,
        planned_sp: figures?.planned_sp ?? data.planned_sp,
        spillovers: figures?.spillovers ?? data.spillovers,
        total_sp_delivered: delivered,
        executed_sp: delivered,
        total_hours_logged: total.hours_logged,
        avg_hours_per_sp: delivered > 0 ? Math.round((total.hours_logged / delivered) * 100) / 100 : 0
      };
      open = false;
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }
</script>

<button type="button" class="btn btn-secondary btn-sm" onclick={openPicker}>Import from snapshots</button>

{#if open}
  <Modal title="Import data from snapshots" hint="Totals are combined. Planned points are filled in if each snapshot is linked to a sprint." onclose={() => (open = false)}>
    {#if error}<Alert>{error}</Alert>{/if}
    <SnapshotChecklist {teamID} bind:selectedIDs />

    {#snippet footer()}
      <button type="button" class="btn btn-secondary" onclick={() => (open = false)}>Cancel</button>
      <button type="button" class="btn btn-primary" onclick={importData} disabled={loading || selectedIDs.length === 0}>
        {loading ? 'Importing…' : 'Import'}
      </button>
    {/snippet}
  </Modal>
{/if}
