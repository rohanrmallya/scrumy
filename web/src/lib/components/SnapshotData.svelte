<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { api, type PreviousData } from '$lib/api';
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
      // Planned capacity, spillovers and epics are not in snapshots, so they stay as entered.
      data = {
        ...data,
        total_sp_delivered: total.story_points,
        executed_sp: total.story_points,
        total_hours_logged: total.hours_logged,
        avg_hours_per_sp: total.avg_hours_per_sp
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
  <Modal title="Import data from snapshots" hint="Select one or more snapshots. Their totals are combined." onclose={() => (open = false)}>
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
