<script lang="ts">
  import type { TrendPoint } from '$lib/forecast';

  // Planned beside delivered for each sprint. The page's table carries the same numbers.
  let { points }: { points: TrendPoint[] } = $props();

  const max = $derived.by(() => {
    const rough = Math.max(4, ...points.flatMap((p) => [p.sprint.target_sp, p.snapshot.stats.delivered_sp])) / 4;
    const mag = 10 ** Math.floor(Math.log10(rough));
    return 4 * mag * ([1, 2, 2.5, 5, 10].find((m) => m * mag >= rough) ?? 10);
  });
  const pct = (v: number) => `${(Math.max(0, v) / max) * 100}%`;

  let active = $state<string | null>(null);
</script>

<div class="legend">
  <span><i class="planned"></i> Planned</span>
  <span><i class="done"></i> Delivered</span>
  <span><i class="unplanned"></i> Delivered, unplanned</span>
</div>

<div class="chart num">
  <div class="axis" aria-hidden="true">
    {#each [1, 0.75, 0.5, 0.25, 0] as step}<span style="bottom:{step * 100}%;">{max * step}</span>{/each}
  </div>
  <div class="scroll">
    <div class="plot">
      {#each [1, 0.75, 0.5, 0.25, 0] as step}<div class="grid" style="bottom:{step * 100}%;"></div>{/each}
      {#each points as { sprint, snapshot } (sprint.sprint_id)}
        {@const s = snapshot.stats}
        <button
          type="button"
          class="group"
          aria-label="{sprint.sprint_name}: planned {sprint.target_sp}, delivered {s.delivered_sp}, of which unplanned {s.delivered_unplanned_sp}"
          onpointerenter={() => (active = sprint.sprint_id)}
          onpointerleave={() => (active = null)}
          onfocus={() => (active = sprint.sprint_id)}
          onblur={() => (active = null)}
        >
          <span class="bar planned" style="height:{pct(sprint.target_sp)};"></span>
          <span class="bar stack-bar" style="height:{pct(s.delivered_sp)};">
            {#if s.delivered_unplanned_sp > 0}
              <span class="unplanned" style="flex:{s.delivered_unplanned_sp};"></span>
            {/if}
            {#if s.delivered_sp > s.delivered_unplanned_sp}
              <span class="done" style="flex:{s.delivered_sp - s.delivered_unplanned_sp};"></span>
            {/if}
          </span>
          {#if active === sprint.sprint_id}
            <span class="tip">
              <strong>{sprint.sprint_name}{sprint.state === 'active' ? ' (so far)' : ''}</strong>
              <span>Planned {sprint.target_sp}</span>
              <span>Delivered {s.delivered_sp}</span>
              <span>Unplanned {s.delivered_unplanned_sp}</span>
            </span>
          {/if}
          <span class="name truncate">{sprint.sprint_name}</span>
        </button>
      {/each}
    </div>
  </div>
</div>

<style>
  .chart { --done: var(--c-primary); --unplanned: var(--c-unplanned); display: flex; gap: 8px; }
  :global(:root[data-theme='dark']) .chart, :global(:root[data-theme='dark']) .legend { --done: #6E88EE; --unplanned: #C4861F; }
  .legend { --done: var(--c-primary); --unplanned: var(--c-unplanned); display: flex; flex-wrap: wrap; gap: 16px; font-size: 12px; color: var(--c-text-2); margin-bottom: 16px; }
  .legend span { display: inline-flex; align-items: center; gap: 6px; }
  .legend i { width: 10px; height: 10px; border-radius: 2px; }
  i.planned, .bar.planned { background: var(--c-bar); }
  .done { background: var(--done); }
  .unplanned { background: var(--unplanned); }
  .axis { position: relative; width: 30px; height: 180px; font-size: 11px; color: var(--c-text-3); }
  .axis span { position: absolute; right: 0; transform: translateY(50%); }
  /* Padding leaves room for the top tick and the sprint names inside the scroll box. */
  .scroll { flex: 1; min-width: 0; overflow-x: auto; margin-top: -60px; padding: 60px 0 24px; }
  .plot { position: relative; display: flex; height: 180px; min-width: 100%; width: max-content; }
  .grid { position: absolute; left: 0; right: 0; height: 1px; background: var(--c-border); }
  .group { position: relative; flex: 1 0 72px; max-width: 120px; display: flex; align-items: flex-end; justify-content: center; gap: 2px; background: none; border: none; padding: 0; }
  .bar { width: 18px; border-radius: 4px 4px 0 0; overflow: hidden; }
  .stack-bar { display: flex; flex-direction: column; gap: 2px; }
  .name { position: absolute; top: calc(100% + 6px); left: 2px; right: 2px; font-size: 11px; color: var(--c-text-3); }
  .tip { position: absolute; bottom: calc(100% - 60px); z-index: 2; display: flex; flex-direction: column; align-items: flex-start; white-space: nowrap; padding: 6px 10px; font-size: 12px; background: var(--c-surface); border: 1px solid var(--c-border-2); border-radius: var(--r-sm); box-shadow: var(--shadow-pop); pointer-events: none; }
</style>
