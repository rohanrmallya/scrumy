<script lang="ts">
  import Icon from '$lib/components/Icon.svelte';
  import type { UserJourney, UserJourneyItem } from '$lib/api';

  let { journey, jiraURL = '' }: { journey: UserJourney; jiraURL?: string } = $props();

  let filter = $state<'all' | 'logged' | 'completed'>('all');

  const shown = $derived(
    journey.items.filter((item) =>
      filter === 'logged' ? !!item.last_logged_date : filter === 'completed' ? item.completed_by_me : true
    )
  );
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

  function csvCell(value: string | number) {
    let text = String(value);
    // Spreadsheets run text starting with these as a formula.
    if (typeof value === 'string' && /^[=+\-@\t\r]/.test(text)) text = `'${text}`;
    return `"${text.replace(/"/g, '""')}"`;
  }

  function exportCSV() {
    const rows: (string | number)[][] = [
      ['Key', 'Summary', 'Type', 'Status', 'Assignee', 'Story points', 'Hours', 'Last logged on', 'Done on', 'Link'],
      ...shown.map((i) => [
        i.key, i.summary, i.issue_type, i.status, i.assignee_name, i.story_points || '',
        i.last_logged_date ? i.hours_logged : '', i.last_logged_date, i.completed_date, issueURL(i.key),
      ]),
    ];
    // The byte order mark makes Excel read the file as UTF-8.
    const csv = '\uFEFF' + rows.map((row) => row.map(csvCell).join(',')).join('\r\n');
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    const suffix = filter === 'all' ? '' : `-${filter}`;
    link.download = `user-journey-${journey.start_date}-to-${journey.end_date}${suffix}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  }
</script>

<div style="display:flex; flex-direction:column; gap:16px;">
  <p class="text-sm">
    <strong>{journey.totals.logged_count}</strong> items logged on ({journey.totals.hours_logged}h) ·
    <strong>{journey.totals.completed_count}</strong> assigned and done ({journey.totals.completed_story_points} SP)
    <span class="text-muted">· {journey.start_date} to {journey.end_date}</span>
  </p>

  <div class="flex items-center justify-between wrap gap-3">
    <div class="segmented">
      {#each [['all', 'All'], ['logged', 'Logged'], ['completed', 'Assigned & done']] as [value, label]}
        <button type="button" class:active={filter === value} aria-pressed={filter === value} onclick={() => (filter = value as typeof filter)}>{label}</button>
      {/each}
    </div>
    <button type="button" class="btn btn-secondary btn-sm" onclick={exportCSV} disabled={shown.length === 0}><Icon name="download" size={14} /> Export CSV</button>
  </div>

  {#each months as [month, items] (month)}
    <div style="overflow-x:auto;">
      <h3 class="font-semibold text-sm" style="margin-bottom:6px;">{monthLabel(month)} · {items.length}</h3>
      <table class="table">
        <thead>
          <tr><th>Work item</th><th>Status</th><th>SP</th><th>Hours</th><th>Done on</th></tr>
        </thead>
        <tbody>
          {#each items as item (item.key)}
            <tr>
              <td>
                <a class="text-primary font-medium" href={issueURL(item.key)} target="_blank" rel="noreferrer">{item.key}</a>
                {item.summary}
                <div class="text-xs text-muted">
                  {item.issue_type}{#if !item.assigned_to_me} · assigned to {item.assignee_name || 'nobody'}{/if}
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
</div>
