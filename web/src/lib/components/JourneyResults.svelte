<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import JourneySummary from './JourneySummary.svelte';
  import type { UserJourney, UserJourneyItem } from '$lib/api';

  // highlights is left out for a journey that is not saved. Without onHighlight
  // they can be read but not changed.
  let { journey, jiraURL = '', highlights, onHighlight }: {
    journey: UserJourney;
    jiraURL?: string;
    highlights?: Record<string, string>;
    onHighlight?: (key: string, note: string | null) => Promise<void>;
  } = $props();

  let view = $state<'summary' | 'items'>('summary');
  let activity = $state<'all' | 'logged' | 'completed'>('all');
  let status = $state('');
  let type = $state('');
  let minHours = $state<number | null>(null);
  let maxHours = $state<number | null>(null);
  let onlyHighlighted = $state(false);

  let editing = $state(''); // issue key whose note is being edited
  let draft = $state('');
  let busy = $state(false);

  const isHighlighted = (key: string) => !!highlights && Object.hasOwn(highlights, key);
  const highlightCount = $derived(journey.items.filter((i) => isHighlighted(i.key)).length);

  // The selected value stays listed even if a refresh removes its last item.
  const options = (values: string[], selected: string) =>
    [...new Set(selected ? [...values, selected] : values)].sort((a, b) => a.localeCompare(b));
  const statuses = $derived(options(journey.items.map((i) => i.status), status));
  const types = $derived(options(journey.items.map((i) => i.issue_type), type));

  const filtered = $derived(
    activity !== 'all' || !!status || !!type || minHours != null || maxHours != null || onlyHighlighted
  );
  const shown = $derived(
    journey.items.filter((item) =>
      (activity === 'logged' ? !!item.last_logged_date : activity === 'completed' ? item.completed_by_me : true) &&
      (!status || item.status === status) &&
      (!type || item.issue_type === type) &&
      (minHours == null || item.hours_logged >= minHours) &&
      (maxHours == null || item.hours_logged <= maxHours) &&
      (!onlyHighlighted || isHighlighted(item.key))
    )
  );

  const round = (n: number) => Math.round(n * 100) / 100;
  const stats = $derived.by(() => {
    const done = shown.filter((i) => i.completed_by_me);
    return {
      hours: round(shown.reduce((sum, i) => sum + i.hours_logged, 0)),
      owned: shown.filter((i) => i.assigned_to_me).length,
      logged: shown.filter((i) => i.last_logged_date).length,
      done: done.length,
      points: round(done.reduce((sum, i) => sum + i.story_points, 0)),
    };
  });

  const issueURL = (key: string) => `${jiraURL.replace(/\/$/, '')}/browse/${key}`;

  // Items arrive newest first, so months come out in that order too.
  const months = $derived.by(() => {
    const groups = new Map<string, UserJourneyItem[]>();
    for (const item of shown) {
      const month = item.activity_date.slice(0, 7);
      if (!groups.has(month)) groups.set(month, []);
      groups.get(month)!.push(item);
    }
    return [...groups];
  });

  function monthLabel(month: string) {
    if (!month) return 'Undated';
    return new Date(`${month}-01T00:00:00`).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
  }

  function clearFilters() {
    activity = 'all';
    status = type = '';
    minHours = maxHours = null;
    onlyHighlighted = false;
  }

  function pickType(picked: string) {
    type = picked;
    view = 'items';
  }

  async function setHighlight(key: string, note: string | null) {
    if (!onHighlight || busy) return;
    busy = true;
    try {
      await onHighlight(key, note);
      editing = '';
    } catch {
      // The page shows the error; the draft stays for another try.
    } finally {
      busy = false;
    }
  }

  function toggleHighlight(key: string) {
    if (!isHighlighted(key)) return setHighlight(key, '');
    if (highlights![key] && !confirm('Remove this highlight and its note?')) return;
    return setHighlight(key, null);
  }

  function editNote(key: string) {
    editing = key;
    draft = highlights?.[key] ?? '';
  }

  function csvCell(value: string | number) {
    let text = String(value);
    // Spreadsheets run text starting with these as a formula.
    if (typeof value === 'string' && /^[=+\-@\t\r]/.test(text)) text = `'${text}`;
    return `"${text.replace(/"/g, '""')}"`;
  }

  function exportCSV() {
    const rows: (string | number)[][] = [
      ['Key', 'Summary', 'Type', 'Status', 'Assignee', 'Story points', 'Hours', 'Last logged on', 'Done on', 'Link',
        ...(highlights ? ['Highlighted', 'Note'] : [])],
      ...shown.map((i) => [
        i.key, i.summary, i.issue_type, i.status, i.assignee_name, i.story_points || '',
        i.last_logged_date ? i.hours_logged : '', i.last_logged_date, i.completed_date, issueURL(i.key),
        ...(highlights ? [isHighlighted(i.key) ? 'Yes' : '', highlights[i.key] ?? ''] : []),
      ]),
    ];
    // The byte order mark makes Excel read the file as UTF-8.
    const csv = '\uFEFF' + rows.map((row) => row.map(csvCell).join(',')).join('\r\n');
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    const suffix = filtered ? '-filtered' : '';
    link.download = `user-journey-${journey.start_date}-to-${journey.end_date}${suffix}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }
</script>

<div style="display:flex; flex-direction:column; gap:16px;">
  <div class="filters" style="margin-bottom:0; align-items:center;">
    <div class="segmented">
      {#each [['all', 'All'], ['logged', 'Logged'], ['completed', 'Assigned & done']] as [value, label]}
        <button type="button" class:active={activity === value} aria-pressed={activity === value} onclick={() => (activity = value as typeof activity)}>{label}</button>
      {/each}
    </div>
    <select class="input input-sm" aria-label="Status" bind:value={status}>
      <option value="">All statuses</option>
      {#each statuses as s}<option value={s}>{s}</option>{/each}
    </select>
    <select class="input input-sm" aria-label="Work item type" bind:value={type}>
      <option value="">All types</option>
      {#each types as t}<option value={t}>{t}</option>{/each}
    </select>
    <div class="flex items-center gap-2 text-sm text-muted">
      Hours
      <input class="input input-sm hours-input" type="number" min="0" step="0.5" placeholder="Min" aria-label="Minimum hours" bind:value={minHours} />
      to
      <input class="input input-sm hours-input" type="number" min="0" step="0.5" placeholder="Max" aria-label="Maximum hours" bind:value={maxHours} />
    </div>
    {#if highlights && (onHighlight || highlightCount > 0)}
      <label class="check"><input type="checkbox" bind:checked={onlyHighlighted} /> Highlighted only <span class="count">{highlightCount}</span></label>
    {/if}
    {#if filtered}
      <button type="button" class="btn btn-ghost btn-sm" onclick={clearFilters}>Clear filters</button>
    {/if}
  </div>

  <div class="stats">
    <div class="stat"><p class="stat-label">Hours logged</p><p class="stat-value">{stats.hours}<small>h</small></p></div>
    <div class="stat"><p class="stat-label">Items owned</p><p class="stat-value">{stats.owned}</p></div>
    <div class="stat"><p class="stat-label">Items logged on</p><p class="stat-value">{stats.logged}</p></div>
    <div class="stat"><p class="stat-label">Assigned and done</p><p class="stat-value">{stats.done} <small>{stats.points} SP</small></p></div>
  </div>

  <div class="view-bar">
    <div class="tabs" style="margin:0; border:none;">
      {#each [['summary', 'Summary by type'], ['items', 'Work items']] as [value, label]}
        <button type="button" class="tab-btn" class:active={view === value} aria-pressed={view === value} onclick={() => (view = value as typeof view)}>
          {label}{#if value === 'items'}<span class="count">{shown.length}</span>{/if}
        </button>
      {/each}
    </div>
    <button type="button" class="btn btn-secondary btn-sm" onclick={exportCSV} disabled={shown.length === 0}><Icon name="download" size={14} /> Export CSV</button>
  </div>

  {#if view === 'summary'}
    <JourneySummary items={shown} onPick={pickType} />
  {:else}
    {#each months as [month, items] (month)}
      <div class="table-wrap">
        <h3 class="font-semibold text-sm" style="margin-bottom:6px;">{monthLabel(month)} · {items.length}</h3>
        <table class="table">
          <thead>
            <tr>
              <th>Work item</th><th>Status</th><th>SP</th><th>Hours</th><th>Done on</th>
            </tr>
          </thead>
          <tbody>
            {#each items as item (item.key)}
              {@const marked = isHighlighted(item.key)}
              <tr class:marked>
                <td>
                  <div class="flex gap-2 items-start">
                    {#if onHighlight}
                      <button type="button" class="btn-icon star" class:on={marked} disabled={busy}
                        aria-pressed={marked} aria-label="Highlight {item.key}" title={marked ? 'Remove highlight' : 'Highlight'}
                        onclick={() => toggleHighlight(item.key)}><Icon name="star" /></button>
                    {:else if marked}
                      <span class="btn-icon star on" title="Highlighted"><Icon name="star" /><span class="sr">Highlighted</span></span>
                    {/if}
                    <div class="grow">
                      <a class="text-primary font-medium" href={issueURL(item.key)} target="_blank" rel="noreferrer">{item.key}</a>
                      {item.summary}
                      <div class="text-xs text-muted">
                        {item.issue_type}{#if !item.assigned_to_me}{' · '}assigned to {item.assignee_name || 'nobody'}{/if}
                      </div>
                      {#if marked && editing === item.key}
                        <form class="flex gap-2 wrap note-form" onsubmit={(e) => { e.preventDefault(); setHighlight(item.key, draft); }}>
                          <!-- svelte-ignore a11y_autofocus -->
                          <input class="input input-sm grow" maxlength="280" autofocus bind:value={draft}
                            aria-label="Note for {item.key}" placeholder="Why is this worth highlighting?"
                            onkeydown={(e) => { if (e.key === 'Escape') editing = ''; }} />
                          <button type="submit" class="btn btn-secondary btn-sm" disabled={busy}>Save</button>
                          <button type="button" class="btn btn-ghost btn-sm" onclick={() => (editing = '')}>Cancel</button>
                        </form>
                      {:else if marked}
                        {#if highlights?.[item.key]}<p class="note">{highlights[item.key]}</p>{/if}
                        {#if onHighlight}
                          <button type="button" class="note-link" onclick={() => editNote(item.key)}>{highlights?.[item.key] ? 'Edit note' : 'Add note'}</button>
                        {/if}
                      {/if}
                    </div>
                  </div>
                </td>
                <td><span class="badge {item.status_category_key === 'done' ? 'badge-success' : ''}">{item.status}</span></td>
                <td>{item.story_points || '–'}</td>
                <td>{item.last_logged_date ? `${item.hours_logged}h` : '–'}</td>
                <td style="white-space:nowrap;">{item.completed_date || '–'}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {:else}
      <p class="text-sm text-muted">No work items found for this selection.</p>
    {/each}
  {/if}
</div>

<style>
  .hours-input { width: 76px; }
  .view-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: var(--sp-3);
    border-bottom: 1px solid var(--c-border);
  }
  /* Keep the columns aligned from one month to the next. */
  .table th:nth-child(2) { width: 130px; }
  .table th:nth-child(3), .table th:nth-child(4) { width: 70px; }
  .table th:nth-child(5) { width: 110px; }
  .table tr.marked td { background: var(--c-warning-lt); }
  .star { width: 24px; height: 24px; margin-top: -2px; }
  .star.on, .star.on:hover:not(:disabled) { color: var(--c-unplanned); }
  .star.on :global(svg) { fill: currentColor; }
  .note { margin-top: 4px; font-size: 13px; overflow-wrap: anywhere; }
  .note-link { background: none; border: none; padding: 0; font-size: 12px; font-weight: 500; color: var(--c-primary); }
  .note-link:hover { text-decoration: underline; }
  .note-form { margin-top: 6px; }
</style>
