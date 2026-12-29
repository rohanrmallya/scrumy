<script lang="ts">
  import Alert from '$lib/components/Alert.svelte';
  import { api, type Contributor } from '$lib/api';
  import Modal from './Modal.svelte';
  import SnapshotChecklist from './SnapshotChecklist.svelte';

  let { teamID, contributors = $bindable() }: { teamID: string; contributors: Contributor[] } = $props();

  interface Person { key: string; name: string; hours: number; include: boolean; contribution: string }

  let open = $state(false);
  let step = $state<'snapshots' | 'people'>('snapshots');
  let loading = $state(false);
  let error = $state('');
  let selectedIDs = $state<string[]>([]);
  let people = $state<Person[]>([]);

  const normalize = (name: string) => name.trim().toLowerCase();
  const existingNames = $derived(new Set(contributors.map((c) => normalize(c.name))));
  const toAdd = $derived(people.filter((p) => p.include && !existingNames.has(normalize(p.name))));

  function openPicker() {
    step = 'snapshots';
    selectedIDs = [];
    people = [];
    error = '';
    open = true;
  }

  async function loadPeople() {
    loading = true;
    error = '';
    try {
      const full = await Promise.all(selectedIDs.map((id) => api.jira.getSnapshot(teamID, id)));
      const byAuthor = new Map<string, { name: string; hours: number }>();
      for (const snap of full) {
        const entries = (snap.all_worklogs && snap.data.leaderboard_all ? snap.data.leaderboard_all : snap.data.leaderboard) ?? [];
        for (const e of entries) {
          if (e.hours_logged <= 0) continue;
          const key = e.author_account_id || e.author_email || normalize(e.author_name);
          const person = byAuthor.get(key) ?? { name: e.author_name, hours: 0 };
          person.hours += e.hours_logged;
          byAuthor.set(key, person);
        }
      }
      people = [...byAuthor]
        .map(([key, p]) => ({ key, ...p, include: true, contribution: `Logged ${p.hours.toFixed(1)} hrs` }))
        .sort((a, b) => b.hours - a.hours || a.name.localeCompare(b.name));
      step = 'people';
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
  }

  function addToList() {
    const added = toAdd.map((p) => ({ name: p.name, contribution: p.contribution.trim() }));
    // Keep rows already typed in; drop only the completely empty ones.
    contributors = [...contributors.filter((c) => c.name.trim() || c.contribution.trim()), ...added];
    open = false;
  }
</script>

<button type="button" class="btn btn-secondary btn-sm" onclick={openPicker}>Add from snapshots</button>

{#if open}
  <Modal
    title="Add contributors from snapshots"
    hint={step === 'snapshots' ? 'Select one or more snapshots.' : 'Everyone who logged work. Untick or edit before adding.'}
    onclose={() => (open = false)}
  >
    {#if error}<Alert>{error}</Alert>{/if}

    {#if step === 'snapshots'}
      <SnapshotChecklist {teamID} bind:selectedIDs />
    {:else}
      {#each people as p (p.key)}
        {@const listed = existingNames.has(normalize(p.name))}
        <div class="entry">
          <input type="checkbox" aria-label="Include {p.name}" bind:checked={p.include} disabled={listed} />
          <span class="person">{p.name}</span>
          {#if listed}
            <span class="text-muted hint grow">Already in the list</span>
          {:else}
            <input class="input grow" aria-label="Contribution for {p.name}" bind:value={p.contribution} disabled={!p.include} />
          {/if}
        </div>
      {:else}
        <p class="text-muted hint">Nobody logged work in the selected snapshots.</p>
      {/each}
    {/if}

    {#snippet footer()}
      {#if step === 'snapshots'}
        <button type="button" class="btn btn-secondary" onclick={() => (open = false)}>Cancel</button>
        <button type="button" class="btn btn-primary" onclick={loadPeople} disabled={loading || selectedIDs.length === 0}>
          {loading ? 'Loading…' : 'Next'}
        </button>
      {:else}
        <button type="button" class="btn btn-secondary" onclick={() => (step = 'snapshots')}>Back</button>
        <button type="button" class="btn btn-primary" onclick={addToList} disabled={toAdd.length === 0}>
          Add {toAdd.length} to list
        </button>
      {/if}
    {/snippet}
  </Modal>
{/if}

<style>
  .entry { display: flex; align-items: center; gap: 10px; font-size: 14px; }
  .person { width: 180px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hint { font-size: 12px; }
</style>
