<script lang="ts">
  import type { UserJourneyItem } from '$lib/api';

  let { items, onPick }: { items: UserJourneyItem[]; onPick: (type: string) => void } = $props();

  const round = (n: number) => Math.round(n * 100) / 100;

  function tally(list: UserJourneyItem[]) {
    return {
      items: list.length,
      owned: list.filter((i) => i.assigned_to_me).length,
      logged: list.filter((i) => i.last_logged_date).length,
      done: list.filter((i) => i.completed_by_me).length,
      points: round(list.reduce((sum, i) => sum + (i.completed_by_me ? i.story_points : 0), 0)),
      hours: round(list.reduce((sum, i) => sum + i.hours_logged, 0)),
    };
  }

  const total = $derived(tally(items));
  const rows = $derived.by(() => {
    const groups = new Map<string, UserJourneyItem[]>();
    for (const item of items) {
      if (!groups.has(item.issue_type)) groups.set(item.issue_type, []);
      groups.get(item.issue_type)!.push(item);
    }
    return [...groups]
      .map(([type, list]) => ({ type, ...tally(list) }))
      .sort((a, b) => b.hours - a.hours || b.items - a.items || a.type.localeCompare(b.type));
  });
  const most = $derived(Math.max(0, ...rows.map((r) => r.hours)));
</script>

{#if rows.length === 0}
  <p class="text-sm text-muted">No work items found for this selection.</p>
{:else}
  <div class="table-wrap">
    <table class="table">
      <thead>
        <tr>
          <th>Work item type</th>
          <th class="hours">Hours logged</th>
          <th class="right">Items</th>
          <th class="right">Owned</th>
          <th class="right">Logged on</th>
          <th class="right">Done</th>
          <th class="right">SP done</th>
        </tr>
      </thead>
      <tbody>
        {#each rows as row (row.type)}
          <tr>
            <td><button type="button" class="type" title="Show these work items" onclick={() => onPick(row.type)}>{row.type || 'No type'}</button></td>
            <td>
              <div class="hours-cell">
                <div class="track" aria-hidden="true">
                  {#if row.hours > 0}<span style="width:{(row.hours / most) * 100}%"></span>{/if}
                </div>
                <strong>{row.hours}h</strong>
                <span class="text-xs text-faint share">{total.hours ? Math.round((row.hours / total.hours) * 100) : 0}%</span>
              </div>
            </td>
            <td class="right">{row.items}</td>
            <td class="right">{row.owned}</td>
            <td class="right">{row.logged}</td>
            <td class="right">{row.done}</td>
            <td class="right">{row.points || '–'}</td>
          </tr>
        {/each}
        <tr class="total-row">
          <td>Total</td>
          <td><div class="hours-cell"><div class="grow"></div><strong>{total.hours}h</strong><span class="share"></span></div></td>
          <td class="right">{total.items}</td>
          <td class="right">{total.owned}</td>
          <td class="right">{total.logged}</td>
          <td class="right">{total.done}</td>
          <td class="right">{total.points || '–'}</td>
        </tr>
      </tbody>
    </table>
  </div>
  <p class="help">Owned means currently assigned to them. Done and SP done count owned items finished in this period.</p>
{/if}

<style>
  .hours { width: 45%; }
  .hours-cell { display: flex; align-items: center; gap: var(--sp-3); }
  .hours-cell strong { min-width: 52px; text-align: right; font-weight: 600; white-space: nowrap; }
  .share { min-width: 32px; text-align: right; }
  .track { flex: 1; min-width: 80px; height: 10px; }
  .track span {
    display: block;
    height: 100%;
    min-width: 2px;
    border-radius: 0 4px 4px 0;
    background: var(--c-primary);
  }
  .type { background: none; border: none; padding: 0; font: inherit; font-weight: 500; text-align: left; }
  .type:hover { color: var(--c-primary); text-decoration: underline; text-underline-offset: 3px; }
</style>
