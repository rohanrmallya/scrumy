<script lang="ts">
  import { api, type JiraIssue, type SnapshotDemo } from '$lib/api';

  let { teamID, snapshotID, demos = $bindable(), issues, jiraURL, isAdmin, onremove }: {
    teamID: string;
    snapshotID: string;
    demos: SnapshotDemo[];
    issues: Record<string, JiraIssue>;
    jiraURL?: string;
    isAdmin: boolean;
    onremove: (issueKey: string) => void;
  } = $props();

  let error = $state('');
  let copied = $state(false);
  // Saves run one at a time so a quick second edit can't be overtaken by the first.
  let queue: Promise<unknown> = Promise.resolve();

  const summaryOf = (d: SnapshotDemo) => issues[d.issue_key]?.summary ?? d.summary;

  const days = $derived.by(() => {
    const scheduled = demos.filter((d) => d.scheduled_at).sort((a, b) => a.scheduled_at.localeCompare(b.scheduled_at));
    const byDay = new Map<string, SnapshotDemo[]>();
    for (const d of scheduled) {
      const day = d.scheduled_at.slice(0, 10);
      byDay.set(day, [...(byDay.get(day) ?? []), d]);
    }
    return [...byDay];
  });
  const unscheduled = $derived(demos.filter((d) => !d.scheduled_at).length);

  const formatDay = (day: string) =>
    new Date(`${day}T00:00`).toLocaleDateString(undefined, { weekday: 'long', month: 'short', day: 'numeric', year: 'numeric' });
  const formatTime = (at: string) => new Date(at).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });

  function schedule(issueKey: string, scheduled_at: string) {
    error = '';
    demos = demos.map((d) => (d.issue_key === issueKey ? { ...d, scheduled_at } : d));
    queue = queue
      .then(() => api.jira.saveDemo(teamID, snapshotID, issueKey, scheduled_at))
      .catch((e) => (error = `Could not save ${issueKey}: ${e.message}`));
  }

  async function copySchedule() {
    const text = days
      .map(([day, list]) =>
        [formatDay(day), ...list.map((d) => `  ${formatTime(d.scheduled_at)}  ${d.issue_key}  ${summaryOf(d)}`)].join('\n')
      )
      .join('\n\n');
    try {
      await navigator.clipboard.writeText(text);
      copied = true;
      setTimeout(() => (copied = false), 2000);
    } catch {
      error = 'Could not copy to the clipboard.';
    }
  }
</script>

{#snippet issueLink(key: string)}
  {#if jiraURL}
    <a href="{jiraURL}/browse/{key}" target="_blank" class="text-primary" style="text-decoration:none;">{key}</a>
  {:else}
    {key}
  {/if}
{/snippet}

{#if error}
  <div style="padding:8px 12px;background:var(--c-danger-lt);color:var(--c-danger);font-size:13px;">⚠️ {error}</div>
{/if}

<div class="card">
  <div class="card-header"><h3 class="font-semibold text-sm">🎬 Demos ({demos.length})</h3></div>
  <div class="card-body" style="padding:0;overflow-x:auto;">
    {#if demos.length === 0}
      <p class="text-xs text-muted empty">
        No demos yet.{isAdmin ? ' Mark issues with “+ Demo” in the Issues tab.' : ''}
      </p>
    {:else}
      <table>
        <thead>
          <tr><th>Key</th><th>Summary</th><th>Date &amp; time</th>{#if isAdmin}<th></th>{/if}</tr>
        </thead>
        <tbody>
          {#each demos as d (d.issue_key)}
            <tr>
              <td class="key">{@render issueLink(d.issue_key)}</td>
              <td>
                {summaryOf(d)}
                {#if !issues[d.issue_key]}<span class="badge badge-warning">No longer in snapshot</span>{/if}
              </td>
              <td style="white-space:nowrap;">
                {#if isAdmin}
                  <input
                    type="datetime-local"
                    class="input"
                    style="width:auto;"
                    aria-label="Demo date and time for {d.issue_key}"
                    value={d.scheduled_at}
                    onchange={(e) => schedule(d.issue_key, e.currentTarget.value)}
                  />
                {:else}
                  {d.scheduled_at ? `${formatDay(d.scheduled_at.slice(0, 10))}, ${formatTime(d.scheduled_at)}` : 'Not scheduled'}
                {/if}
              </td>
              {#if isAdmin}
                <td>
                  <button type="button" class="btn-icon" aria-label="Remove {d.issue_key} from demos" onclick={() => onremove(d.issue_key)}>✕</button>
                </td>
              {/if}
            </tr>
          {/each}
        </tbody>
      </table>
    {/if}
  </div>
</div>

{#if demos.length > 0}
  <div class="card">
    <div class="card-header">
      <h3 class="font-semibold text-sm">🗓 Schedule</h3>
      <button type="button" class="btn btn-secondary btn-sm" onclick={copySchedule} disabled={days.length === 0}>
        {copied ? 'Copied ✓' : 'Copy schedule'}
      </button>
    </div>
    <div class="card-body" style="display:flex;flex-direction:column;gap:14px;">
      {#each days as [day, list] (day)}
        <div>
          <h4 class="font-semibold text-sm">{formatDay(day)}</h4>
          {#each list as d (d.issue_key)}
            <div class="slot">
              <span class="font-semibold">{formatTime(d.scheduled_at)}</span>
              <span class="key">{@render issueLink(d.issue_key)}</span>
              <span>{summaryOf(d)}</span>
            </div>
          {/each}
        </div>
      {:else}
        <p class="text-xs text-muted">Nothing scheduled yet.</p>
      {/each}
      {#if unscheduled > 0}
        <p class="text-xs text-muted">{unscheduled} still to be scheduled.</p>
      {/if}
    </div>
  </div>
{/if}

<style>
  table { width: 100%; border-collapse: collapse; text-align: left; font-size: 12px; }
  th, td { padding: 10px 16px; border-bottom: 1px solid var(--c-border); }
  th { font-weight: 600; color: var(--c-text-3); background: var(--c-bg); }
  .key { font-weight: 600; white-space: nowrap; }
  .empty { padding: 30px 16px; text-align: center; }
  .slot { display: flex; gap: 14px; padding: 6px 0; font-size: 13px; }
</style>
