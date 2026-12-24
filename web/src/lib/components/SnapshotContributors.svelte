<script lang="ts">
  import { api, type Contributor, type JiraSnapshot } from '$lib/api';

  let { teamID, contributors = $bindable() }: { teamID: string; contributors: Contributor[] } = $props();

  interface Person { key: string; name: string; hours: number; include: boolean; contribution: string }

  let open = $state(false);
  let step = $state<'snapshots' | 'people'>('snapshots');
  let loading = $state(false);
  let error = $state('');
  let snapshots = $state<JiraSnapshot[]>([]);
  let selectedIDs = $state<string[]>([]);
  let people = $state<Person[]>([]);

  const normalize = (name: string) => name.trim().toLowerCase();
  const existingNames = $derived(new Set(contributors.map((c) => normalize(c.name))));
  const toAdd = $derived(people.filter((p) => p.include && !existingNames.has(normalize(p.name))));

  // Hours are summed across snapshots, so shared dates would be counted more than once.
  const overlapping = $derived.by(() => {
    const picked = snapshots.filter((s) => selectedIDs.includes(s.id));
    return picked.some((a, i) =>
      picked.slice(i + 1).some((b) => a.all_worklogs || b.all_worklogs || (a.start_date <= b.end_date && b.start_date <= a.end_date))
    );
  });

  async function openPicker() {
    open = true;
    step = 'snapshots';
    selectedIDs = [];
    people = [];
    error = '';
    loading = true;
    try {
      snapshots = await api.jira.listSnapshots(teamID);
    } catch (e: any) {
      error = e.message;
    } finally {
      loading = false;
    }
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

<svelte:window onkeydown={(e) => { if (open && e.key === 'Escape') open = false; }} />

<button type="button" class="btn btn-secondary btn-sm" onclick={openPicker}>+ Add from Snapshots</button>

{#if open}
  <div
    class="overlay"
    role="dialog"
    aria-modal="true"
    aria-labelledby="snapshot-contributors-title"
    tabindex="-1"
    onclick={(e) => { if (e.target === e.currentTarget) open = false; }}
    onkeydown={() => {}}
  >
    <div class="dialog">
      <div class="dialog-header">
        <div>
          <h3 id="snapshot-contributors-title" class="font-semibold">Add contributors from snapshots</h3>
          <p class="text-muted hint">
            {step === 'snapshots' ? 'Select one or more snapshots.' : 'Everyone who logged work. Untick or edit before adding.'}
          </p>
        </div>
        <button type="button" class="btn-icon" aria-label="Close" onclick={() => (open = false)}>✕</button>
      </div>

      <div class="dialog-body">
        {#if error}<p style="color:var(--c-danger);font-size:13px;">⚠️ {error}</p>{/if}

        {#if loading}
          <div class="flex items-center gap-3"><span class="spinner"></span><span class="text-muted">Loading…</span></div>
        {:else if step === 'snapshots'}
          {#each snapshots as s (s.id)}
            <label class="row">
              <input type="checkbox" value={s.id} bind:group={selectedIDs} />
              <span class="grow font-semibold">{s.name}</span>
              <span class="text-muted hint">{s.all_worklogs ? 'All worklogs' : `${s.start_date} → ${s.end_date}`}</span>
            </label>
          {:else}
            <p class="text-muted hint">No snapshots yet for this team.</p>
          {/each}
        {:else}
          {#if overlapping}
            <p class="hint" style="color:var(--c-warning);">The selected snapshots cover overlapping dates, so some hours may be counted twice.</p>
          {/if}
          {#each people as p (p.key)}
            {@const listed = existingNames.has(normalize(p.name))}
            <div class="row">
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
      </div>

      <div class="dialog-footer">
        {#if step === 'snapshots'}
          <button type="button" class="btn btn-secondary" onclick={() => (open = false)}>Cancel</button>
          <button type="button" class="btn btn-primary" onclick={loadPeople} disabled={loading || selectedIDs.length === 0}>
            Next
          </button>
        {:else}
          <button type="button" class="btn btn-secondary" onclick={() => (step = 'snapshots')}>Back</button>
          <button type="button" class="btn btn-primary" onclick={addToList} disabled={toAdd.length === 0}>
            Add {toAdd.length} to list
          </button>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .overlay {
    position: fixed;
    inset: 0;
    z-index: 1000;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
    background: rgba(0, 0, 0, 0.55);
  }
  .dialog {
    display: flex;
    flex-direction: column;
    width: 640px;
    max-width: 100%;
    max-height: 85vh;
    background: var(--c-surface);
    border: 1px solid var(--c-border);
    border-radius: 12px;
    box-shadow: var(--shadow-xl);
    text-transform: none;
    letter-spacing: 0;
    font-weight: normal;
  }
  .dialog-header, .dialog-footer {
    display: flex;
    justify-content: space-between;
    gap: 8px;
    padding: 14px 20px;
  }
  .dialog-header { border-bottom: 1px solid var(--c-border); }
  .dialog-footer { justify-content: flex-end; border-top: 1px solid var(--c-border); }
  .dialog-body {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 16px 20px;
    overflow-y: auto;
  }
  .row { display: flex; align-items: center; gap: 10px; font-size: 14px; }
  .person { width: 180px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .hint { font-size: 12px; }
</style>
